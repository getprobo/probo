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

package slack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/log"
	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/crypto/cipher"
	"go.probo.inc/probo/pkg/gid"
)

const bindTestURL = "https://hooks.slack.com/commands/T-BIND/1/token"

type (
	storedBindCallback struct {
		ciphertext []byte
		createdAt  time.Time
		expiresAt  time.Time
	}

	bindTestBackend struct {
		cipher.Backend
		onEncrypt func()
		onDecrypt func()
	}
)

func (b bindTestBackend) EncryptWithContext(ctx context.Context, encryptionContext map[string]string, data []byte) ([]byte, error) {
	b.onEncrypt()

	return b.Backend.EncryptWithContext(ctx, encryptionContext, data)
}

func (b bindTestBackend) DecryptWithContext(ctx context.Context, encryptionContext map[string]string, data []byte) ([]byte, error) {
	b.onDecrypt()

	return b.Backend.DecryptWithContext(ctx, encryptionContext, data)
}

func bindPromptDatabase(t *testing.T) (*pg.Client, gid.GID, string) {
	t.Helper()

	client, orgID, teamID := executionAdapterDatabase(t)
	t.Cleanup(
		func() {
			require.NoError(
				t,
				client.WithConn(
					context.Background(),
					func(ctx context.Context, conn pg.Querier) error {
						_, err := conn.Exec(ctx, `DELETE FROM slackbot_bind_callbacks WHERE team_id = $1`, teamID)

						return err
					},
				),
			)
		},
	)

	return client, orgID, teamID
}

func readBindCallback(t *testing.T, client *pg.Client, teamID, userID string) *storedBindCallback {
	t.Helper()

	var row storedBindCallback

	err := client.WithConn(
		t.Context(),
		func(ctx context.Context, conn pg.Querier) error {
			return conn.QueryRow(
				ctx,
				`SELECT encrypted_response_url, created_at, expires_at
				 FROM slackbot_bind_callbacks WHERE team_id = $1 AND user_id = $2`,
				teamID,
				userID,
			).Scan(&row.ciphertext, &row.createdAt, &row.expiresAt)
		},
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	require.NoError(t, err)

	return &row
}

func execBindTest(t *testing.T, client *pg.Client, query string, args ...any) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(
		t,
		client.WithConn(
			ctx,
			func(ctx context.Context, conn pg.Querier) error {
				tag, err := conn.Exec(ctx, query, args...)
				if err == nil {
					assert.Equal(t, int64(1), tag.RowsAffected())
				}

				return err
			},
		),
	)
}

func bindTestKeyring(t *testing.T) *cipher.Keyring {
	t.Helper()

	ring, err := cipher.NewKeyring(map[string]cipher.Backend{"v1": testEncryptionKey()}, "v1")
	require.NoError(t, err)

	return ring
}

func TestNormalizeSlackResponseURL(t *testing.T) {
	t.Parallel()

	t.Run(
		"accepts slack command response urls",
		func(t *testing.T) {
			t.Parallel()

			got, err := normalizeSlackResponseURL(
				" https://hooks.slack.com/commands/T123/1/abc ",
			)
			require.NoError(t, err)
			assert.Equal(t, "https://hooks.slack.com/commands/T123/1/abc", got)
		},
	)

	t.Run(
		"rejects non-slack hosts",
		func(t *testing.T) {
			t.Parallel()

			_, err := normalizeSlackResponseURL("https://example.com/commands/T123/1/abc")
			require.Error(t, err)
		},
	)
}

func TestBindPromptService_BindingConfirmedReplacesEphemeral(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	client, _, teamID := bindPromptDatabase(t)
	service := NewBindPromptService(client, bindTestKeyring(t), log.NewLogger())
	subject := IdentitySubject(teamID, "U-BIND")

	var (
		posts      int
		postedURL  string
		postedBody map[string]any
	)

	service.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			posts++
			postedURL = req.URL.String()

			defer func() { _ = req.Body.Close() }()

			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}

			if err := json.Unmarshal(body, &postedBody); err != nil {
				return nil, err
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       http.NoBody,
				Header:     make(http.Header),
			}, nil
		}),
	}

	require.NoError(t, service.RememberResponseURL(ctx, teamID, "U-BIND", bindTestURL+"-old"))
	require.NoError(t, service.RememberResponseURL(ctx, teamID, "U-BIND", bindTestURL))
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject(teamID, "U-other")))
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject(uniqueSlackTeamID(t), "U-BIND")))
	assert.Zero(t, posts)
	require.NoError(t, service.BindingConfirmed(ctx, subject))
	require.NoError(t, service.BindingConfirmed(ctx, subject))

	assert.Nil(t, readBindCallback(t, client, teamID, "U-BIND"))
	assert.Equal(t, 1, posts)
	assert.Equal(t, bindTestURL, postedURL)
	assert.Equal(t, true, postedBody["replace_original"])
	assert.Equal(t, SlashResponseTypeEphemeral, postedBody["response_type"])
	assert.Equal(t, bindSlashLinkedText, postedBody["text"])
}

func TestBindPromptService_LegacyWriterAndNamedReader(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	client, _, teamID := bindPromptDatabase(t)
	service := NewBindPromptService(client, testEncryptionKey(), log.NewLogger())
	require.NoError(t, service.RememberResponseURL(ctx, teamID, "U", bindTestURL))
	row := readBindCallback(t, client, teamID, "U")
	require.NotNil(t, row)
	raw, err := cipher.Decrypt(row.ciphertext, testEncryptionKey())
	require.NoError(t, err)
	assert.Equal(t, bindTestURL, string(raw))

	service.encryptionKey = bindTestKeyring(t)

	var posted bool

	service.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			posted = true

			assert.Equal(t, bindTestURL, req.URL.String())

			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}),
	}
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject(teamID, "U")))
	assert.True(t, posted)
}

func TestBindPromptService_RejectsEmptyTeamOrUserBeforeEncryption(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	client, _, teamID := bindPromptDatabase(t)
	key := bindTestBackend{
		onEncrypt: func() { t.Fatal("encrypted with empty team or user") },
		onDecrypt: func() { t.Fatal("decrypted with empty team or user") },
	}
	service := NewBindPromptService(client, key, log.NewLogger())

	require.Error(t, service.RememberResponseURL(ctx, "", "U", bindTestURL))
	require.Error(t, service.RememberResponseURL(ctx, teamID, "", bindTestURL))
	require.Error(t, service.RememberResponseURL(ctx, "", "", bindTestURL))
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject("", "U")))
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject(teamID, "")))
	require.NoError(t, service.BindingConfirmed(ctx, IdentitySubject("", "")))
}

func TestBindPromptService_IsolatesEncryptionByTeamAndUser(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	client, orgID, teamID := bindPromptDatabase(t)
	ring := bindTestKeyring(t)
	service := NewBindPromptService(client, ring, log.NewLogger())
	service.httpClient = &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("posted a mismatched callback")

			return nil, nil
		}),
	}

	teamAB := teamID + "ab"
	teamA := teamID + "a"

	t.Cleanup(
		func() {
			require.NoError(
				t,
				client.WithConn(
					context.Background(),
					func(ctx context.Context, conn pg.Querier) error {
						_, err := conn.Exec(
							ctx,
							`DELETE FROM slackbot_bind_callbacks WHERE team_id IN ($1, $2)`,
							teamAB,
							teamA,
						)

						return err
					},
				),
			)
		},
	)

	require.NoError(t, service.RememberResponseURL(ctx, teamAB, "c", bindTestURL))
	row := readBindCallback(t, client, teamAB, "c")
	require.NotNil(t, row)

	// Copying ciphertext to a boundary-colliding or mismatched (team_id, user_id) row must fail decrypt.
	for _, target := range []struct {
		team string
		user string
	}{
		{teamA, "bc"},
		{teamAB, "U-other"},
		{teamID, "c"},
	} {
		execBindTest(
			t,
			client,
			`INSERT INTO slackbot_bind_callbacks (team_id, user_id, encrypted_response_url, created_at, expires_at)
			 VALUES ($1, $2, $3, NOW(), NOW() + INTERVAL '30 minutes')`,
			target.team,
			target.user,
			row.ciphertext,
		)
		require.Error(t, service.BindingConfirmed(ctx, IdentitySubject(target.team, target.user)))
		assert.NotNil(t, readBindCallback(t, client, target.team, target.user))
	}

	// Cross-domain ciphertext encrypted under a tenant scope must fail decrypt for a bind callback.
	tenantSealed, err := ring.Encrypt(
		ctx,
		orgID.TenantID(),
		[]byte(bindTestURL),
	)
	require.NoError(t, err)
	execBindTest(
		t,
		client,
		`INSERT INTO slackbot_bind_callbacks (team_id, user_id, encrypted_response_url, created_at, expires_at)
		 VALUES ($1, 'U-tenant', $2, NOW(), NOW() + INTERVAL '30 minutes')`,
		teamID,
		tenantSealed,
	)
	require.Error(t, service.BindingConfirmed(ctx, IdentitySubject(teamID, "U-tenant")))
	assert.NotNil(t, readBindCallback(t, client, teamID, "U-tenant"))
}

func TestBindPromptService_ConsumesOnlyVerifiedSnapshot(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"expiry", "decryption failure", "ciphertext migration", "replaced during decryption"} {
		t.Run(
			scenario,
			func(t *testing.T) {
				t.Parallel()

				ctx := t.Context()
				client, _, teamID := bindPromptDatabase(t)
				ring := bindTestKeyring(t)
				service := NewBindPromptService(client, ring, log.NewLogger())
				service.httpClient = &http.Client{
					Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
						t.Fatal("posted a stale callback")

						return nil, nil
					}),
				}
				require.NoError(t, service.RememberResponseURL(ctx, teamID, "U", bindTestURL))
				row := readBindCallback(t, client, teamID, "U")
				require.NotNil(t, row)
				assert.Equal(t, 30*time.Minute, row.expiresAt.Sub(row.createdAt))

				switch scenario {
				case "expiry":
					now := row.expiresAt.Add(time.Second)
					service.now = func() time.Time { return now }
					service.encryptionKey = bindTestBackend{onDecrypt: func() { t.Fatal("decrypted after expiry") }}
					row = nil
				case "decryption failure":
					service.encryptionKey = cipher.EncryptionKey{9}
				case "ciphertext migration":
					resealed, err := ring.EncryptWithContext(
						ctx,
						coredata.SlackbotBindCallbackEncryptionContext(teamID, "U"),
						[]byte(bindTestURL),
					)
					require.NoError(t, err)

					row.ciphertext = resealed
					service.encryptionKey = bindTestBackend{
						Backend: ring,
						onDecrypt: func() {
							execBindTest(
								t,
								client,
								`UPDATE slackbot_bind_callbacks SET encrypted_response_url = $2 WHERE team_id = $1`,
								teamID,
								resealed,
							)
						},
					}
				case "replaced during decryption":
					replacement, err := ring.EncryptWithContext(
						ctx,
						coredata.SlackbotBindCallbackEncryptionContext(teamID, "U"),
						[]byte(bindTestURL+"-newer"),
					)
					require.NoError(t, err)

					row.ciphertext = replacement
					service.encryptionKey = bindTestBackend{
						Backend: ring,
						onDecrypt: func() {
							execBindTest(
								t,
								client,
								`UPDATE slackbot_bind_callbacks SET encrypted_response_url = $2 WHERE team_id = $1 AND user_id = 'U'`,
								teamID,
								replacement,
							)
						},
					}
				}

				err := service.BindingConfirmed(ctx, IdentitySubject(teamID, "U"))
				if scenario == "decryption failure" {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}

				assert.Equal(t, row, readBindCallback(t, client, teamID, "U"))
			},
		)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
