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

package probodconfig

type MailerConfig struct {
	MailerInterval int        `json:"mailer-interval"`
	SenderName     string     `json:"sender-name,omitempty"`
	SenderEmail    string     `json:"sender-email,omitempty"`
	SMTP           SMTPConfig `json:"smtp,omitzero"`
}

const (
	// SMTPAuthPassword signs in with User and Password (AUTH PLAIN). It is the
	// default when Auth is empty.
	SMTPAuthPassword = "password"
	// SMTPAuthMicrosoftOAuth2 signs in to Exchange Online as User with a
	// Microsoft Entra token (AUTH XOAUTH2).
	SMTPAuthMicrosoftOAuth2 = "microsoft-oauth2"
)

type SMTPConfig struct {
	Addr        string `json:"addr,omitempty"`
	User        string `json:"user,omitempty"`
	Password    string `json:"password,omitempty"`
	TLSRequired bool   `json:"tls-required"`
	HelloName   string `json:"hello-name,omitempty"`
	Auth        string `json:"auth,omitempty"`
	// Microsoft only applies when Auth is SMTPAuthMicrosoftOAuth2.
	Microsoft SMTPMicrosoftConfig `json:"microsoft,omitzero"`
}

// SMTPMicrosoftConfig identifies a Microsoft Entra application. Leave it empty
// to use the Azure default credential chain (e.g. a managed identity).
type SMTPMicrosoftConfig struct {
	TenantID     string `json:"tenant-id,omitempty"`
	ClientID     string `json:"client-id,omitempty"`
	ClientSecret string `json:"client-secret,omitempty"`
}
