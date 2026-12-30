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

package notification

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/packages/emails"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/emaillocale"
	"go.probo.inc/probo/pkg/gid"
)

func sendDocumentNotification(
	ctx context.Context,
	tx pg.Tx,
	scope coredata.Scoper,
	kind notificationKind,
	organizationID gid.GID,
	recipientID gid.GID,
	documentIDs []gid.GID,
	mailer *Mailer,
	baseURL string,
) error {
	if len(documentIDs) == 0 {
		return nil
	}

	if mailer == nil {
		return fmt.Errorf("cannot send notification email: mailer is not configured")
	}

	var loaded coredata.Documents
	if err := loaded.LoadByIDs(ctx, tx, scope, documentIDs); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return fmt.Errorf("cannot load documents for notification: %w", err)
	}

	if len(loaded) == 0 {
		return nil
	}

	var profiles coredata.MembershipProfiles
	if err := profiles.LoadByIDs(ctx, tx, scope, []gid.GID{recipientID}); err != nil && !errors.Is(err, coredata.ErrResourceNotFound) {
		return fmt.Errorf("cannot load notification recipient: %w", err)
	}

	if len(profiles) == 0 {
		return nil
	}

	recipient := profiles[0]

	organization := &coredata.Organization{}
	if err := organization.LoadByID(ctx, tx, scope, organizationID); err != nil {
		return fmt.Errorf("cannot load notification organization: %w", err)
	}

	type notificationDocument struct {
		summary emails.DocumentSummary
		path    string
	}

	rows := make([]notificationDocument, 0, len(loaded))
	for _, document := range loaded {
		documentPath, err := documentDestinationPath(kind, organizationID, document.ID)
		if err != nil {
			return fmt.Errorf("cannot build document destination path: %w", err)
		}

		rows = append(rows, notificationDocument{
			summary: emails.DocumentSummary{
				Title: document.Title,
				Type:  document.DocumentType.String(),
			},
			path: documentPath,
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].summary.Title < rows[j].summary.Title
	})

	paths := make([]string, len(rows))
	documents := make([]emails.DocumentSummary, len(rows))

	for i, row := range rows {
		paths[i] = row.path
		documents[i] = row.summary
	}

	mainPath, err := mainDestinationPath(kind, organizationID)
	if err != nil {
		return fmt.Errorf("cannot build main destination path: %w", err)
	}

	settingsPath, err := SettingsPath(ctx, tx, organizationID)
	if err != nil {
		return fmt.Errorf("cannot build notification settings path: %w", err)
	}

	links, err := mailer.LinkPaths(ctx, tx, recipient, append(paths, mainPath, settingsPath))
	if err != nil {
		return fmt.Errorf("cannot build notification links: %w", err)
	}

	for i := range documents {
		documents[i].URL = links[i]
	}

	mainURL := links[len(documents)]
	settingsURL := links[len(documents)+1]

	locale, err := emaillocale.ForProfile(ctx, tx, recipient)
	if err != nil {
		return fmt.Errorf("cannot resolve email locale: %w", err)
	}

	email, err := renderNotificationEmail(
		ctx,
		kind,
		recipient,
		locale,
		organization.Name,
		mainURL,
		documents,
		settingsURL,
		baseURL,
	)
	if err != nil {
		return fmt.Errorf("cannot render notification email: %w", err)
	}

	if err := email.Insert(ctx, tx); err != nil {
		return fmt.Errorf("cannot insert notification email: %w", err)
	}

	return nil
}

func renderNotificationEmail(
	ctx context.Context,
	kind notificationKind,
	recipient *coredata.MembershipProfile,
	locale emails.Locale,
	organizationName string,
	mainURL string,
	documents []emails.DocumentSummary,
	settingsURL string,
	baseURL string,
) (*coredata.Email, error) {
	emailPresenter := emails.NewPresenter(baseURL, recipient.FullName, locale)

	var (
		subject  string
		textBody string
		htmlBody *string
		err      error
	)

	switch kind {
	case notificationKindSigning:
		subject, textBody, htmlBody, err = emailPresenter.RenderDocumentSigning(ctx, mainURL, organizationName, documents, settingsURL)
	case notificationKindApproval:
		subject, textBody, htmlBody, err = emailPresenter.RenderDocumentApproval(ctx, mainURL, organizationName, documents, settingsURL)
	default:
		return nil, fmt.Errorf("unknown notification kind %q", kind)
	}

	if err != nil {
		return nil, fmt.Errorf("cannot render notification email body: %w", err)
	}

	return coredata.NewEmail(
		recipient.FullName,
		recipient.EmailAddress,
		subject,
		textBody,
		htmlBody,
		&coredata.EmailOptions{
			SenderName: new(organizationName),
		},
	), nil
}
