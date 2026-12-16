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
	"go.probo.inc/probo/pkg/gid"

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
		pg         *pg.Client
		key        cipher.EncryptionKey
		baseURL    *baseurl.BaseURL
		logger     *kitlog.Logger
		httpClient *http.Client
		handler    http.Handler
		push       *pushsvc.PushService
		nanoDB     *sql.DB
		caFile     string
	}

	checkinOrgKey struct{}

	orgIdentityCA struct {
		pg  *pg.Client
		key cipher.EncryptionKey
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

	storageDB, caFile, err := openNanoMDM(ctx, cfg.Postgres)
	if err != nil {
		return nil, err
	}

	store, err := pgsql.New(pgsql.WithDB(storageDB), pgsql.WithLogger(log.NopLogger))
	if err != nil {
		_ = storageDB.Close()

		removeFile(caFile)

		return nil, fmt.Errorf("cannot open NanoMDM storage: %w", err)
	}

	verifier := &orgIdentityCA{pg: cfg.PG, key: cfg.Key}
	nano := nanomdmsvc.New(store, nanomdmsvc.WithLogger(log.NopLogger))
	checked := certauth.New(nano, store, certauth.WithLogger(log.NopLogger))

	var handler http.Handler = httpmdm.CheckinAndCommandHandler(checked, log.NopLogger)

	handler = httpmdm.CertVerifyMiddleware(handler, verifier, log.NopLogger)
	handler = httpmdm.CertExtractMdmSignatureMiddleware(
		handler,
		httpmdm.MdmSignatureVerifierFunc(cryptoutil.VerifyMdmSignature),
	)
	handler = requireCheckinOrganization(handler)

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
		nanoDB:  storageDB,
		caFile:  caFile,
		push: pushsvc.New(
			store,
			&encryptedPushCerts{pg: cfg.PG, key: cfg.Key},
			nanopush.NewFactory(),
			log.NopLogger,
		),
	}

	return engine, nil
}

func (e *Engine) Close() error {
	if e == nil {
		return nil
	}

	var err error
	if e.nanoDB != nil {
		err = e.nanoDB.Close()
	}

	removeFile(e.caFile)

	return err
}

// Handler is the NanoMDM check-in endpoint. It does not expose NanoMDM's
// HTTP API. Commands are queued by Probo after the owner confirms them.
func (e *Engine) Handler() http.Handler {
	if e == nil {
		return nil
	}

	return e.handler
}

func requireCheckinOrganization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		organizationID, err := OrganizationFromCheckinPath(r.URL.Path)
		if err != nil {
			http.NotFound(w, r)

			return
		}

		ctx := context.WithValue(r.Context(), checkinOrgKey{}, organizationID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (v *orgIdentityCA) Verify(ctx context.Context, cert *x509.Certificate) error {
	if cert == nil {
		return fmt.Errorf("missing MDM certificate")
	}

	organizationID, ok := ctx.Value(checkinOrgKey{}).(gid.GID)
	if !ok {
		return fmt.Errorf("missing organization")
	}

	connection := &coredata.MDMConnection{}

	err := v.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			return connection.LoadByOrganizationID(
				ctx,
				conn,
				coredata.NewScopeFromObjectID(organizationID),
				organizationID,
			)
		},
	)
	if err != nil {
		return fmt.Errorf("cannot load MDM identity CA: %w", err)
	}

	if len(connection.EncryptedIdentityCA) == 0 {
		return fmt.Errorf("no MDM identity CA is configured")
	}

	pem, err := decryptString(connection.EncryptedIdentityCA, v.key)
	if err != nil {
		return err
	}

	verifier, err := certverify.NewPoolVerifier([]byte(pem), nil, x509.ExtKeyUsageClientAuth)
	if err != nil {
		return fmt.Errorf("cannot verify MDM certificate: %w", err)
	}

	if err := verifier.Verify(ctx, cert); err != nil {
		return fmt.Errorf("cannot verify MDM certificate: %w", err)
	}

	return nil
}

func openNanoMDM(ctx context.Context, cfg PostgresConfig) (db *sql.DB, caFile string, err error) {
	if cfg.CACertBundle != "" {
		caFile, err = writeCAFile(cfg.CACertBundle)
		if err != nil {
			return nil, "", err
		}
	}

	defer func() {
		if err != nil {
			removeFile(caFile)
			caFile = ""
		}
	}()

	bootstrapDSN, err := postgresDSN(cfg, false, caFile)
	if err != nil {
		return nil, "", err
	}

	bootstrap, err := sql.Open("postgres", bootstrapDSN)
	if err != nil {
		return nil, "", fmt.Errorf("cannot open NanoMDM database: %w", err)
	}

	if err = bootstrap.PingContext(ctx); err != nil {
		_ = bootstrap.Close()

		return nil, "", fmt.Errorf("cannot reach NanoMDM database: %w", err)
	}

	if _, err = bootstrap.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS nanomdm"); err != nil {
		_ = bootstrap.Close()

		return nil, "", fmt.Errorf("cannot create NanoMDM schema: %w", err)
	}

	_ = bootstrap.Close()

	dsn, err := postgresDSN(cfg, true, caFile)
	if err != nil {
		return nil, "", err
	}

	db, err = sql.Open("postgres", dsn)
	if err != nil {
		return nil, "", fmt.Errorf("cannot open NanoMDM database: %w", err)
	}

	db.SetMaxOpenConns(4)

	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()

		return nil, "", fmt.Errorf("cannot reach NanoMDM database: %w", err)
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

		return nil, "", fmt.Errorf("cannot inspect NanoMDM schema: %w", err)
	}

	if !ready {
		if _, err = db.ExecContext(ctx, pgsql.Schema); err != nil {
			_ = db.Close()

			return nil, "", fmt.Errorf("cannot apply NanoMDM schema: %w", err)
		}
	}

	return db, caFile, nil
}

func writeCAFile(bundle string) (string, error) {
	file, err := os.CreateTemp("", "probo-pg-ca-*.pem")
	if err != nil {
		return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
	}

	if _, err := file.WriteString(bundle); err != nil {
		_ = file.Close()
		removeFile(file.Name())

		return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
	}

	if err := file.Close(); err != nil {
		removeFile(file.Name())

		return "", fmt.Errorf("cannot store postgres CA bundle: %w", err)
	}

	return file.Name(), nil
}

func removeFile(path string) {
	if path == "" {
		return
	}

	_ = os.Remove(path)
}

func postgresDSN(cfg PostgresConfig, nanoSchema bool, caFile string) (string, error) {
	query := url.Values{}
	// lib/pq has no sslmode=prefer. Without a CA bundle the main
	// client also connects without TLS.
	query.Set("sslmode", "disable")
	query.Set("connect_timeout", "10")

	if nanoSchema {
		query.Set("search_path", "nanomdm")
	}

	if caFile != "" {
		query.Set("sslmode", "verify-ca")
		query.Set("sslrootcert", caFile)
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
