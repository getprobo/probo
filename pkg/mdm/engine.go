// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package mdm

import (
	"context"
	"crypto/x509"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sync"

	"github.com/micromdm/nanolib/log"
	"github.com/micromdm/nanomdm/certverify"
	"github.com/micromdm/nanomdm/cryptoutil"
	httpmdm "github.com/micromdm/nanomdm/http/mdm"
	"github.com/micromdm/nanomdm/push/nanopush"
	pushsvc "github.com/micromdm/nanomdm/push/service"
	"github.com/micromdm/nanomdm/service/certauth"
	nanomdmsvc "github.com/micromdm/nanomdm/service/nanomdm"
	"github.com/micromdm/nanomdm/storage/pgsql"
	"go.gearno.de/kit/httpclient"
	kitlog "go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"

	_ "github.com/lib/pq"
)

type (
	PostgresConfig struct {
		Addr         string
		Username     string
		Password     string
		Database     string
		CACertBundle string
	}

	EngineConfig struct {
		PG       *pg.Client
		Key      cipher.EncryptionKey
		Postgres PostgresConfig
		BaseURL  *baseurl.BaseURL
		Logger   *kitlog.Logger
	}

	Engine struct {
		pg          *pg.Client
		key         cipher.EncryptionKey
		baseURL     *baseurl.BaseURL
		logger      *kitlog.Logger
		httpClient  *http.Client
		handler     http.Handler
		push        *pushsvc.PushService
		identityCAs *identityCAs
	}

	identityCAs struct {
		mu   sync.RWMutex
		pems []string
	}
)

func NewEngine(ctx context.Context, cfg EngineConfig) (*Engine, error) {
	if cfg.PG == nil {
		return nil, fmt.Errorf("postgres client is required")
	}

	if cfg.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	if cfg.BaseURL == nil {
		return nil, fmt.Errorf("base URL is required")
	}

	storageDB, err := openNanoMDM(ctx, cfg.Postgres)
	if err != nil {
		return nil, err
	}

	store, err := pgsql.New(pgsql.WithDB(storageDB), pgsql.WithLogger(log.NopLogger))
	if err != nil {
		_ = storageDB.Close()

		return nil, fmt.Errorf("cannot open NanoMDM storage: %w", err)
	}

	cas := &identityCAs{}
	nano := nanomdmsvc.New(store, nanomdmsvc.WithLogger(log.NopLogger))
	checked := certauth.New(nano, store, certauth.WithLogger(log.NopLogger))
	var handler http.Handler = httpmdm.CheckinAndCommandHandler(checked, log.NopLogger)
	handler = httpmdm.CertVerifyMiddleware(handler, cas, log.NopLogger)
	handler = httpmdm.CertExtractMdmSignatureMiddleware(
		handler,
		httpmdm.MdmSignatureVerifierFunc(cryptoutil.VerifyMdmSignature),
	)

	engine := &Engine{
		pg:      cfg.PG,
		key:     cfg.Key,
		baseURL: cfg.BaseURL,
		logger:  cfg.Logger,
		httpClient: httpclient.DefaultPooledClient(
			httpclient.WithLogger(cfg.Logger),
			httpclient.WithSSRFProtection(),
		),
		handler: handler,
		push: pushsvc.New(
			store,
			&encryptedPushCerts{pg: cfg.PG, key: cfg.Key},
			nanopush.NewFactory(),
			log.NopLogger,
		),
		identityCAs: cas,
	}

	if err := engine.loadIdentityCAs(ctx); err != nil {
		_ = storageDB.Close()

		return nil, err
	}

	return engine, nil
}

// Handler is the NanoMDM check-in endpoint. It does not expose NanoMDM's
// HTTP API. Commands are queued by Probo after the owner confirms them.
func (e *Engine) Handler() http.Handler {
	if e == nil {
		return nil
	}

	return e.handler
}

func (p *identityCAs) Add(pem string) {
	if pem == "" {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, existing := range p.pems {
		if existing == pem {
			return
		}
	}

	p.pems = append(p.pems, pem)
}

func (p *identityCAs) Verify(ctx context.Context, cert *x509.Certificate) error {
	if cert == nil {
		return fmt.Errorf("missing MDM certificate")
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	if len(p.pems) == 0 {
		return fmt.Errorf("no MDM identity CA is configured")
	}

	var lastErr error
	for _, pem := range p.pems {
		verifier, err := certverify.NewPoolVerifier([]byte(pem), nil, x509.ExtKeyUsageClientAuth)
		if err != nil {
			lastErr = err
			continue
		}

		if err := verifier.Verify(ctx, cert); err != nil {
			lastErr = err
			continue
		}

		return nil
	}

	if lastErr != nil {
		return fmt.Errorf("cannot verify MDM certificate: %w", lastErr)
	}

	return fmt.Errorf("cannot verify MDM certificate")
}

func (e *Engine) loadIdentityCAs(ctx context.Context) error {
	var records []coredata.IdentityCARecord

	err := e.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			var err error
			records, err = coredata.LoadEncryptedIdentityCAs(ctx, conn)
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return err
	}

	for _, record := range records {
		pem, err := decryptString(record.EncryptedIdentityCA, e.key)
		if err != nil {
			return err
		}

		e.identityCAs.Add(pem)
	}

	return nil
}

func openNanoMDM(ctx context.Context, cfg PostgresConfig) (*sql.DB, error) {
	bootstrapDSN, err := postgresDSN(cfg, false)
	if err != nil {
		return nil, err
	}

	bootstrap, err := sql.Open("postgres", bootstrapDSN)
	if err != nil {
		return nil, fmt.Errorf("cannot open NanoMDM database: %w", err)
	}

	if err := bootstrap.PingContext(ctx); err != nil {
		_ = bootstrap.Close()

		return nil, fmt.Errorf("cannot reach NanoMDM database: %w", err)
	}

	if _, err := bootstrap.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS nanomdm"); err != nil {
		_ = bootstrap.Close()

		return nil, fmt.Errorf("cannot create NanoMDM schema: %w", err)
	}

	_ = bootstrap.Close()

	dsn, err := postgresDSN(cfg, true)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("cannot open NanoMDM database: %w", err)
	}

	db.SetMaxOpenConns(4)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("cannot reach NanoMDM database: %w", err)
	}

	var ready bool
	err = db.QueryRowContext(
		ctx,
		`
SELECT EXISTS (
    SELECT 1
    FROM information_schema.tables
    WHERE table_schema = 'nanomdm'
      AND table_name = 'commands'
)
`,
	).Scan(&ready)
	if err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("cannot inspect NanoMDM schema: %w", err)
	}

	if !ready {
		if _, err := db.ExecContext(ctx, pgsql.Schema); err != nil {
			_ = db.Close()

			return nil, fmt.Errorf("cannot apply NanoMDM schema: %w", err)
		}
	}

	return db, nil
}

func postgresDSN(cfg PostgresConfig, nanoSchema bool) (string, error) {
	query := url.Values{}
	query.Set("sslmode", "disable")
	query.Set("connect_timeout", "10")
	if nanoSchema {
		query.Set("search_path", "nanomdm")
	}

	if cfg.CACertBundle != "" {
		file, err := os.CreateTemp("", "probo-pg-ca-*.pem")
		if err != nil {
			return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
		}

		if _, err := file.WriteString(cfg.CACertBundle); err != nil {
			_ = file.Close()

			return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
		}

		if err := file.Close(); err != nil {
			return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
		}

		query.Set("sslmode", "verify-ca")
		query.Set("sslrootcert", file.Name())
	}

	endpoint := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Username, cfg.Password),
		Host:     cfg.Addr,
		Path:     "/" + cfg.Database,
		RawQuery: query.Encode(),
	}

	return endpoint.String(), nil
}
