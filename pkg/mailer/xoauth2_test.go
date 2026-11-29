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

package mailer

import (
	"context"
	"encoding/base64"
	"errors"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type staticCredential struct {
	token  string
	err    error
	scopes []string
}

func (c *staticCredential) GetToken(
	_ context.Context,
	opts policy.TokenRequestOptions,
) (azcore.AccessToken, error) {
	c.scopes = opts.Scopes

	return azcore.AccessToken{Token: c.token, ExpiresOn: time.Now().Add(time.Hour)}, c.err
}

// serveSMTP accepts one session, answers AUTH with authReplies in order and
// reports every line the client sent.
func serveSMTP(t *testing.T, authReplies ...string) (string, <-chan []string) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	received := make(chan []string, 1)

	go func() {
		var lines []string

		defer func() { received <- lines }()

		conn, err := listener.Accept()
		if err != nil {
			return
		}

		defer func() { _ = conn.Close() }()

		text := textproto.NewConn(conn)
		_ = text.PrintfLine("220 localhost ESMTP")

		inAuth, inData := false, false

		for {
			line, err := text.ReadLine()
			if err != nil {
				return
			}

			lines = append(lines, line)
			command, _, _ := strings.Cut(line, " ")

			switch {
			case inData:
				if line == "." {
					inData = false
					_ = text.PrintfLine("250 OK")
				}
			case command == "QUIT":
				_ = text.PrintfLine("221 Bye")
				return
			case command == "AUTH" || inAuth:
				reply := authReplies[0]
				authReplies = authReplies[1:]
				inAuth = strings.HasPrefix(reply, "334")
				_ = text.PrintfLine("%s", reply)
			case command == "DATA":
				inData = true
				_ = text.PrintfLine("354 Go ahead")
			default:
				_ = text.PrintfLine("250 OK")
			}
		}
	}()

	return listener.Addr().String(), received
}

func newTestHandler(addr string, credential azcore.TokenCredential) *sendingHandler {
	return &sendingHandler{
		senderEmail: "sender@example.com",
		smtp: SMTPConfig{
			Addr:            addr,
			User:            "sender@example.com",
			HelloName:       "localhost",
			TokenCredential: credential,
		},
	}
}

func authLine(mechanism string, response string) string {
	return "AUTH " + mechanism + " " + base64.StdEncoding.EncodeToString([]byte(response))
}

func TestSendMail_Authentication(t *testing.T) {
	t.Parallel()

	send := func(t *testing.T, h *sendingHandler) error {
		t.Helper()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		return h.sendMail(ctx, []string{"recipient@example.com"}, []byte("Subject: test\r\n\r\nbody"))
	}

	t.Run(
		"signs in with XOAUTH2 when a token credential is set",
		func(t *testing.T) {
			t.Parallel()

			addr, received := serveSMTP(t, "235 Authenticated")
			credential := &staticCredential{token: "token"}

			require.NoError(t, send(t, newTestHandler(addr, credential)))

			lines := <-received
			assert.Contains(
				t,
				lines,
				authLine("XOAUTH2", "user=sender@example.com\x01auth=Bearer token\x01\x01"),
			)
			assert.Contains(t, lines, "RCPT TO:<recipient@example.com>")
			assert.Equal(t, []string{exchangeOnlineScope}, credential.scopes)
		},
	)

	t.Run(
		"signs in with PLAIN when a password is set",
		func(t *testing.T) {
			t.Parallel()

			addr, received := serveSMTP(t, "235 Authenticated")
			h := newTestHandler(addr, nil)
			h.smtp.Password = "password"

			require.NoError(t, send(t, h))
			assert.Contains(t, <-received, authLine("PLAIN", "\x00sender@example.com\x00password"))
		},
	)

	for name, replies := range map[string][]string{
		"fails when the token is refused":             {"535 5.7.3 Authentication unsuccessful"},
		"fails when the token is challenged with 334": {"334 eyJzdGF0dXMiOiI0MDEifQ==", "501 Aborted"},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				addr, received := serveSMTP(t, replies...)

				err := send(t, newTestHandler(addr, &staticCredential{token: "token"}))

				require.ErrorContains(t, err, "SMTP authentication error")

				for _, line := range <-received {
					assert.False(t, strings.HasPrefix(line, "MAIL"), "mail sent without authentication")
				}
			},
		)
	}

	t.Run(
		"fails without connecting when no token can be obtained",
		func(t *testing.T) {
			t.Parallel()

			tokenErr := errors.New("no identity")
			h := newTestHandler("127.0.0.1:1", &staticCredential{err: tokenErr})

			require.ErrorIs(t, send(t, h), tokenErr)
		},
	)
}

func TestXOAuth2Auth_Start(t *testing.T) {
	t.Parallel()

	auth := &xoauth2Auth{user: "sender@example.com", token: "token", host: "smtp.office365.com"}

	for name, server := range map[string]smtp.ServerInfo{
		"refuses an unencrypted connection": {Name: "smtp.office365.com"},
		"refuses another host":              {Name: "smtp.example.com", TLS: true},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				_, response, err := auth.Start(&server)

				require.Error(t, err)
				assert.Nil(t, response)
			},
		)
	}
}

func TestNewMicrosoftTokenCredential_Validation(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ tenantID, clientID, clientSecret string }{
		"client ID without secret": {clientID: "client"},
		"tenant ID without secret": {tenantID: "tenant"},
		"secret without tenant ID": {clientID: "client", clientSecret: "secret"},
		"secret without client ID": {tenantID: "tenant", clientSecret: "secret"},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				t.Parallel()

				_, err := NewMicrosoftTokenCredential(tc.tenantID, tc.clientID, tc.clientSecret)

				assert.Error(t, err)
			},
		)
	}
}
