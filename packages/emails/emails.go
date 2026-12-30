// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package emails

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
	"time"

	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/brand"
)

//go:embed dist
var Templates embed.FS

const maxVisibleItems = 3

type (
	PresenterConfig struct {
		APIBaseURL                      string
		BaseURL                         string
		PoweredByLogoPath               string
		SenderCompanyName               string
		SenderCompanyWebsiteURL         string
		SenderCompanyLogoPath           string
		SenderCompanyHeadquarterAddress string
	}

	CommonVariables struct {
		// Static variables
		APIBaseURL                      string
		BaseURL                         string
		DisplayBaseURL                  string
		PoweredByLogoURL                string
		SenderCompanyName               string
		SenderCompanyWebsiteURL         string
		SenderCompanyLogoURL            string
		SenderCompanyHeadquarterAddress string
		ShowPoweredBy                   bool

		// Other common variables
		RecipientFullName string

		Locale Locale
		// Email clients do not support logical CSS properties, so templates
		// mirror right-to-left layouts with these values.
		Direction   string
		RightToLeft bool
		EndAlign    string
	}

	Presenter struct {
		config            PresenterConfig
		RecipientFullName string
		locale            Locale
	}

	// DocumentSummary is a document listed in an email. Type is the document
	// type value, such as "POLICY". The presenter translates it.
	DocumentSummary struct {
		Title string
		Type  string
		URL   string
	}

	TaskSummary struct {
		ID       string
		Title    string
		URL      string
		Deadline *time.Time
	}

	taskView struct {
		Title   string
		URL     string
		DueDate string
	}

	NotificationDigestOrganization struct {
		Name       string
		Signatures []DocumentSummary
		Approvals  []DocumentSummary
		Tasks      []TaskSummary
		DueTasks   []TaskSummary
	}

	notificationDigestOrganizationView struct {
		Name                string
		Signatures          []DocumentSummary
		RemainingSignatures int
		Approvals           []DocumentSummary
		RemainingApprovals  int
		Tasks               []taskView
		RemainingTasks      int
		DueTasks            []taskView
		RemainingDueTasks   int
	}
)

// FormatDueDate formats a task deadline in English. Deadlines are calendar
// days stored at midnight UTC. A nil deadline is empty.
func FormatDueDate(deadline *time.Time) string {
	return LocaleEnglish.formatDate(deadline)
}

func DefaultPresenterConfig(baseURL string) PresenterConfig {
	return PresenterConfig{
		APIBaseURL:                      baseURL, // always API base URL
		BaseURL:                         baseURL, // can change to custom domain when needed
		PoweredByLogoPath:               brand.StaticPath(brand.PoweredByLogo),
		SenderCompanyName:               "Probo",
		SenderCompanyWebsiteURL:         "https://www.probo.com",
		SenderCompanyLogoPath:           brand.StaticPath(brand.SenderCompanyLogo),
		SenderCompanyHeadquarterAddress: "Probo Inc · 490 Post St, STE 640, San Francisco, CA 94102, US",
	}
}

func NewPresenterFromConfig(cfg PresenterConfig, fullName string, locale Locale) *Presenter {
	return &Presenter{
		config:            cfg,
		RecipientFullName: fullName,
		locale:            locale,
	}
}

func NewPresenter(baseURL string, fullName string, locale Locale) *Presenter {
	return NewPresenterFromConfig(
		DefaultPresenterConfig(baseURL),
		fullName,
		locale,
	)
}

var (
	confirmEmailHTMLTemplate                           = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/confirm-email.html.tmpl"))
	confirmEmailTextTemplate                           = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/confirm-email.txt.tmpl"))
	passwordResetHTMLTemplate                          = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/password-reset.html.tmpl"))
	passwordResetTextTemplate                          = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/password-reset.txt.tmpl"))
	invitationHTMLTemplate                             = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/invitation.html.tmpl"))
	invitationTextTemplate                             = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/invitation.txt.tmpl"))
	documentApprovalHTMLTemplate                       = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/document-approval.html.tmpl"))
	documentApprovalTextTemplate                       = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/document-approval.txt.tmpl"))
	documentSigningHTMLTemplate                        = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/document-signing.html.tmpl"))
	documentSigningTextTemplate                        = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/document-signing.txt.tmpl"))
	documentExportHTMLTemplate                         = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/document-export.html.tmpl"))
	documentExportTextTemplate                         = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/document-export.txt.tmpl"))
	frameworkExportHTMLTemplate                        = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/framework-export.html.tmpl"))
	frameworkExportTextTemplate                        = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/framework-export.txt.tmpl"))
	compliancePortalAccessHTMLTemplate                 = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/compliance-portal-access.html.tmpl"))
	compliancePortalAccessTextTemplate                 = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/compliance-portal-access.txt.tmpl"))
	compliancePortalDocumentAccessRejectedHTMLTemplate = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/compliance-portal-document-access-rejected.html.tmpl"))
	compliancePortalDocumentAccessRejectedTextTemplate = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/compliance-portal-document-access-rejected.txt.tmpl"))
	magicLinkHTMLTemplate                              = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/magic-link.html.tmpl"))
	magicLinkTextTemplate                              = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/magic-link.txt.tmpl"))
	electronicSignatureCertificateHTMLTemplate         = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/electronic-signature-certificate.html.tmpl"))
	electronicSignatureCertificateTextTemplate         = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/electronic-signature-certificate.txt.tmpl"))
	mailingListSubscriptionHTMLTemplate                = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/mailing-list-subscription.html.tmpl"))
	mailingListSubscriptionTextTemplate                = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/mailing-list-subscription.txt.tmpl"))
	mailingListUnsubscriptionHTMLTemplate              = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/mailing-list-unsubscription.html.tmpl"))
	mailingListUnsubscriptionTextTemplate              = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/mailing-list-unsubscription.txt.tmpl"))
	mailingListUpdatesHTMLTemplate                     = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/mailing-list-updates.html.tmpl"))
	mailingListUpdatesTextTemplate                     = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/mailing-list-updates.txt.tmpl"))
	logExportHTMLTemplate                              = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/log-export.html.tmpl"))
	logExportTextTemplate                              = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/log-export.txt.tmpl"))
	taskAssignedHTMLTemplate                           = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/task-assigned.html.tmpl"))
	taskAssignedTextTemplate                           = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/task-assigned.txt.tmpl"))
	taskMentionedHTMLTemplate                          = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/task-mentioned.html.tmpl"))
	taskMentionedTextTemplate                          = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/task-mentioned.txt.tmpl"))
	taskDueHTMLTemplate                                = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/task-due.html.tmpl"))
	taskDueTextTemplate                                = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/task-due.txt.tmpl"))
	notificationDigestHTMLTemplate                     = htmltemplate.Must(htmltemplate.ParseFS(Templates, "dist/notification-digest.html.tmpl"))
	notificationDigestTextTemplate                     = texttemplate.Must(texttemplate.ParseFS(Templates, "dist/notification-digest.txt.tmpl"))
)

func formatDisplayBaseURL(rawURL string) string {
	trimmed := strings.TrimPrefix(rawURL, "https://")
	trimmed = strings.TrimPrefix(trimmed, "http://")

	return strings.TrimRight(trimmed, "/")
}

func capItems[T any](items []T) ([]T, int) {
	if len(items) <= maxVisibleItems {
		return items, 0
	}

	return items[:maxVisibleItems], len(items) - maxVisibleItems
}

// countDistinctTasks counts a task once when it appears in several lists.
func countDistinctTasks(lists ...[]TaskSummary) int {
	seen := make(map[string]struct{})

	for _, tasks := range lists {
		for _, task := range tasks {
			seen[task.ID] = struct{}{}
		}
	}

	return len(seen)
}

// T translates key. args alternates placeholder names and values.
func (v *CommonVariables) T(key string, args ...any) string {
	return v.Locale.translate(key, args...)
}

// TN translates key in the plural form that count needs, and fills {{count}}.
func (v *CommonVariables) TN(key string, count int, args ...any) string {
	return v.Locale.translatePlural(key, count, args...)
}

// TParts translates key and cuts it around placeholder.
func (v *CommonVariables) TParts(key string, placeholder string, args ...any) MessageParts {
	return v.Locale.translateParts(key, placeholder, args...)
}

func (p *Presenter) documentViews(documents []DocumentSummary) []DocumentSummary {
	views := make([]DocumentSummary, 0, len(documents))

	for _, document := range documents {
		if document.Type != "" {
			document.Type = p.locale.documentTypeLabel(document.Type)
		}

		views = append(views, document)
	}

	return views
}

func (p *Presenter) taskViews(tasks []TaskSummary) []taskView {
	views := make([]taskView, 0, len(tasks))

	for _, task := range tasks {
		views = append(
			views,
			taskView{
				Title:   task.Title,
				URL:     task.URL,
				DueDate: p.locale.formatDate(task.Deadline),
			},
		)
	}

	return views
}

func (p *Presenter) getCommonVariables() (*CommonVariables, error) {
	apiBaseURL := baseurl.MustParse(p.config.APIBaseURL)
	poweredByLogoURL := apiBaseURL.AppendPath(p.config.PoweredByLogoPath).MustString()

	var senderCompanyLogoURL string
	if p.config.SenderCompanyLogoPath != "" {
		senderCompanyLogoURL = apiBaseURL.AppendPath(p.config.SenderCompanyLogoPath).MustString()
	}

	direction, endAlign := "ltr", "right"
	if p.locale.isRightToLeft() {
		direction, endAlign = "rtl", "left"
	}

	return &CommonVariables{
		APIBaseURL:                      p.config.APIBaseURL,
		BaseURL:                         p.config.BaseURL,
		DisplayBaseURL:                  formatDisplayBaseURL(p.config.BaseURL),
		PoweredByLogoURL:                poweredByLogoURL,
		SenderCompanyName:               p.config.SenderCompanyName,
		SenderCompanyWebsiteURL:         p.config.SenderCompanyWebsiteURL,
		SenderCompanyLogoURL:            senderCompanyLogoURL,
		SenderCompanyHeadquarterAddress: p.config.SenderCompanyHeadquarterAddress,
		ShowPoweredBy:                   p.config.SenderCompanyName != "Probo",
		RecipientFullName:               p.RecipientFullName,
		Locale:                          p.locale,
		Direction:                       direction,
		RightToLeft:                     p.locale.isRightToLeft(),
		EndAlign:                        endAlign,
	}, nil
}

// getOrganizationVariables swaps Probo branding for the organization name
// when no organization logo is configured.
func (p *Presenter) getOrganizationVariables(organizationName string) (*CommonVariables, error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return nil, err
	}

	hasNoCustomLogo := p.config.SenderCompanyLogoPath == "" || p.config.SenderCompanyLogoPath == brand.StaticPath(brand.SenderCompanyLogo)
	if organizationName != "" && vars.SenderCompanyName == "Probo" && hasNoCustomLogo {
		vars.SenderCompanyName = organizationName
		vars.SenderCompanyLogoURL = ""
		vars.SenderCompanyWebsiteURL = ""
		vars.SenderCompanyHeadquarterAddress = ""
		vars.ShowPoweredBy = organizationName != "Probo"
	}

	return vars, nil
}

func (p *Presenter) RenderConfirmEmail(ctx context.Context, confirmationURLPath string, confirmationTokenParam string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	confirmationUrl := baseurl.
		MustParse(vars.BaseURL).
		AppendPath(confirmationURLPath).
		WithQuery("token", confirmationTokenParam).
		MustString()

	data := struct {
		*CommonVariables
		ConfirmationUrl string
	}{
		CommonVariables: vars,
		ConfirmationUrl: confirmationUrl,
	}

	textBody, htmlBody, err = renderEmail(confirmEmailTextTemplate, confirmEmailHTMLTemplate, data)

	return vars.T("confirmEmail.subject"), textBody, htmlBody, err
}

func (p *Presenter) RenderPasswordReset(ctx context.Context, resetPasswordURLPath string, resetPasswordToken string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	resetUrl := baseurl.
		MustParse(vars.BaseURL).
		AppendPath(resetPasswordURLPath).
		WithQuery("token", resetPasswordToken).
		MustString()

	data := struct {
		*CommonVariables
		ResetUrl string
	}{
		CommonVariables: vars,
		ResetUrl:        resetUrl,
	}

	textBody, htmlBody, err = renderEmail(passwordResetTextTemplate, passwordResetHTMLTemplate, data)

	return vars.T("passwordReset.subject"), textBody, htmlBody, err
}

func (p *Presenter) RenderInvitation(ctx context.Context, invitationURLPath string, invitationToken string, organizationName string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	invitationURL := baseurl.
		MustParse(vars.BaseURL).
		AppendPath(invitationURLPath).
		WithQuery("token", invitationToken).
		MustString()

	data := struct {
		*CommonVariables
		InvitationUrl    string
		OrganizationName string
	}{
		CommonVariables:  vars,
		InvitationUrl:    invitationURL,
		OrganizationName: organizationName,
	}

	textBody, htmlBody, err = renderEmail(invitationTextTemplate, invitationHTMLTemplate, data)

	return vars.T("invitation.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderDocumentApproval(
	ctx context.Context,
	approvalURL string,
	organizationName string,
	documents []DocumentSummary,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleDocs, remaining := capItems(p.documentViews(documents))

	data := struct {
		*CommonVariables
		ApprovalUrl             string
		OrganizationName        string
		Documents               []DocumentSummary
		TotalCount              int
		RemainingCount          int
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		ApprovalUrl:             approvalURL,
		OrganizationName:        organizationName,
		Documents:               visibleDocs,
		TotalCount:              len(documents),
		RemainingCount:          remaining,
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(documentApprovalTextTemplate, documentApprovalHTMLTemplate, data)

	return vars.T("documentApproval.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderDocumentSigning(
	ctx context.Context,
	signingURL string,
	organizationName string,
	documents []DocumentSummary,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleDocs, remaining := capItems(p.documentViews(documents))

	data := struct {
		*CommonVariables
		SigningUrl              string
		OrganizationName        string
		Documents               []DocumentSummary
		TotalCount              int
		RemainingCount          int
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		SigningUrl:              signingURL,
		OrganizationName:        organizationName,
		Documents:               visibleDocs,
		TotalCount:              len(documents),
		RemainingCount:          remaining,
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(documentSigningTextTemplate, documentSigningHTMLTemplate, data)

	return vars.T("documentSigning.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderTaskAssigned(
	ctx context.Context,
	tasksURL string,
	organizationName string,
	tasks []TaskSummary,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleTasks, remaining := capItems(p.taskViews(tasks))

	data := struct {
		*CommonVariables
		TasksUrl                string
		OrganizationName        string
		Tasks                   []taskView
		TotalCount              int
		RemainingCount          int
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		TasksUrl:                tasksURL,
		OrganizationName:        organizationName,
		Tasks:                   visibleTasks,
		TotalCount:              len(tasks),
		RemainingCount:          remaining,
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(taskAssignedTextTemplate, taskAssignedHTMLTemplate, data)

	return vars.T("taskAssigned.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderTaskMentioned(
	ctx context.Context,
	tasksURL string,
	organizationName string,
	tasks []TaskSummary,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleTasks, remaining := capItems(p.taskViews(tasks))

	data := struct {
		*CommonVariables
		TasksUrl                string
		OrganizationName        string
		Tasks                   []taskView
		TotalCount              int
		RemainingCount          int
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		TasksUrl:                tasksURL,
		OrganizationName:        organizationName,
		Tasks:                   visibleTasks,
		TotalCount:              len(tasks),
		RemainingCount:          remaining,
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(taskMentionedTextTemplate, taskMentionedHTMLTemplate, data)

	return vars.T("taskMentioned.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderTaskDue(
	ctx context.Context,
	tasksURL string,
	organizationName string,
	dueSoonTasks []TaskSummary,
	overdueTasks []TaskSummary,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleDueSoonTasks, remainingDueSoonTasks := capItems(p.taskViews(dueSoonTasks))
	visibleOverdueTasks, remainingOverdueTasks := capItems(p.taskViews(overdueTasks))

	data := struct {
		*CommonVariables
		TasksUrl                string
		OrganizationName        string
		TotalCount              int
		DueSoonTasks            []taskView
		RemainingDueSoonTasks   int
		OverdueTasks            []taskView
		RemainingOverdueTasks   int
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		TasksUrl:                tasksURL,
		OrganizationName:        organizationName,
		TotalCount:              len(dueSoonTasks) + len(overdueTasks),
		DueSoonTasks:            visibleDueSoonTasks,
		RemainingDueSoonTasks:   remainingDueSoonTasks,
		OverdueTasks:            visibleOverdueTasks,
		RemainingOverdueTasks:   remainingOverdueTasks,
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(taskDueTextTemplate, taskDueHTMLTemplate, data)

	return vars.T("taskDue.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderNotificationDigest(
	ctx context.Context,
	organization NotificationDigestOrganization,
	notificationSettingsURL string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organization.Name)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleSigs, remSigs := capItems(p.documentViews(organization.Signatures))
	visibleApprovals, remApprovals := capItems(p.documentViews(organization.Approvals))
	visibleTasks, remTasks := capItems(p.taskViews(organization.Tasks))
	visibleDueTasks, remDueTasks := capItems(p.taskViews(organization.DueTasks))
	totalCount := len(organization.Signatures) + len(organization.Approvals) + countDistinctTasks(organization.Tasks, organization.DueTasks)

	view := notificationDigestOrganizationView{
		Name:                organization.Name,
		Signatures:          visibleSigs,
		RemainingSignatures: remSigs,
		Approvals:           visibleApprovals,
		RemainingApprovals:  remApprovals,
		Tasks:               visibleTasks,
		RemainingTasks:      remTasks,
		DueTasks:            visibleDueTasks,
		RemainingDueTasks:   remDueTasks,
	}

	data := struct {
		*CommonVariables
		OrganizationName        string
		TotalCount              int
		Organizations           []notificationDigestOrganizationView
		NotificationSettingsUrl string
	}{
		CommonVariables:         vars,
		OrganizationName:        organization.Name,
		TotalCount:              totalCount,
		Organizations:           []notificationDigestOrganizationView{view},
		NotificationSettingsUrl: notificationSettingsURL,
	}

	textBody, htmlBody, err = renderEmail(notificationDigestTextTemplate, notificationDigestHTMLTemplate, data)

	return vars.T("notificationDigest.subject", "organization", organization.Name), textBody, htmlBody, err
}

func (p *Presenter) RenderDocumentExport(ctx context.Context, downloadUrl string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		DownloadUrl string
	}{
		CommonVariables: vars,
		DownloadUrl:     downloadUrl,
	}

	textBody, htmlBody, err = renderEmail(documentExportTextTemplate, documentExportHTMLTemplate, data)

	return vars.T("documentExport.subject"), textBody, htmlBody, err
}

func (p *Presenter) RenderFrameworkExport(ctx context.Context, downloadUrl string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		DownloadUrl string
	}{
		CommonVariables: vars,
		DownloadUrl:     downloadUrl,
	}

	textBody, htmlBody, err = renderEmail(frameworkExportTextTemplate, frameworkExportHTMLTemplate, data)

	return vars.T("frameworkExport.subject"), textBody, htmlBody, err
}

func (p *Presenter) RenderLogExport(ctx context.Context, downloadUrl string, isSCIMEvent bool) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	exportKey := "auditLogExport"
	if isSCIMEvent {
		exportKey = "scimEventExport"
	}

	subject = vars.T(exportKey + ".subject")

	data := struct {
		*CommonVariables
		Subject     string
		Body        string
		DownloadUrl string
	}{
		CommonVariables: vars,
		Subject:         subject,
		Body:            vars.T(exportKey + ".body"),
		DownloadUrl:     downloadUrl,
	}

	textBody, htmlBody, err = renderEmail(logExportTextTemplate, logExportHTMLTemplate, data)

	return subject, textBody, htmlBody, err
}

func (p *Presenter) RenderCompliancePortalAccess(ctx context.Context, organizationName string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		OrganizationName string
	}{
		CommonVariables:  vars,
		OrganizationName: organizationName,
	}

	textBody, htmlBody, err = renderEmail(compliancePortalAccessTextTemplate, compliancePortalAccessHTMLTemplate, data)

	return vars.T("compliancePortalAccess.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderCompliancePortalDocumentAccessRejected(
	ctx context.Context,
	fileNames []string,
	organizationName string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	visibleFiles, remaining := capItems(fileNames)

	data := struct {
		*CommonVariables
		FileNames        []string
		TotalCount       int
		RemainingCount   int
		OrganizationName string
	}{
		CommonVariables:  vars,
		FileNames:        visibleFiles,
		TotalCount:       len(fileNames),
		RemainingCount:   remaining,
		OrganizationName: organizationName,
	}

	textBody, htmlBody, err = renderEmail(compliancePortalDocumentAccessRejectedTextTemplate, compliancePortalDocumentAccessRejectedHTMLTemplate, data)

	return vars.T("documentAccessRejected.subject", "organization", organizationName), textBody, htmlBody, err
}

func (p *Presenter) RenderMagicLink(ctx context.Context, magicLinkUrlPath string, tokenString string, tokenDuration time.Duration, organizationName string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		MagicLinkURL      string
		DurationInMinutes int
		OrganizationName  string
	}{
		CommonVariables:   vars,
		MagicLinkURL:      baseurl.MustParse(vars.BaseURL).AppendPath(magicLinkUrlPath).WithQuery("token", tokenString).MustString(),
		DurationInMinutes: int(tokenDuration.Minutes()),
		OrganizationName:  organizationName,
	}

	textBody, htmlBody, err = renderEmail(magicLinkTextTemplate, magicLinkHTMLTemplate, data)

	return vars.T("magicLink.subject", "organization", organizationName), textBody, htmlBody, err
}

// RenderElectronicSignatureCertificate renders the certificate-of-completion
// email. An empty documentName falls back to the translated documentType, and
// an empty customSubject to the translated default subject.
func (p *Presenter) RenderElectronicSignatureCertificate(
	ctx context.Context,
	documentType string,
	documentName string,
	customSubject string,
) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getCommonVariables()
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	documentTypeLabel := p.locale.signatureDocumentTypeLabel(documentType)

	if documentName == "" {
		documentName = documentTypeLabel
	}

	subject = customSubject
	if subject == "" {
		subject = vars.T("certificate.subject", "document", documentTypeLabel)
	}

	data := struct {
		*CommonVariables
		DocumentName string
		Subject      string
	}{
		CommonVariables: vars,
		DocumentName:    documentName,
		Subject:         subject,
	}

	textBody, htmlBody, err = renderEmail(electronicSignatureCertificateTextTemplate, electronicSignatureCertificateHTMLTemplate, data)

	return subject, textBody, htmlBody, err
}

func (p *Presenter) RenderMailingListSubscription(ctx context.Context, organizationName string, confirmURL string, unsubscribeURL string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		OrganizationName string
		ConfirmURL       string
		UnsubscribeURL   string
	}{
		CommonVariables:  vars,
		OrganizationName: organizationName,
		ConfirmURL:       confirmURL,
		UnsubscribeURL:   unsubscribeURL,
	}

	textBody, htmlBody, err = renderEmail(mailingListSubscriptionTextTemplate, mailingListSubscriptionHTMLTemplate, data)
	if err != nil {
		return "", "", nil, err
	}

	return vars.T("mailingListSubscription.subject", "organization", organizationName), textBody, htmlBody, nil
}

func (p *Presenter) RenderMailingListUnsubscription(ctx context.Context, organizationName string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		OrganizationName string
	}{
		CommonVariables:  vars,
		OrganizationName: organizationName,
	}

	textBody, htmlBody, err = renderEmail(mailingListUnsubscriptionTextTemplate, mailingListUnsubscriptionHTMLTemplate, data)
	if err != nil {
		return "", "", nil, err
	}

	return vars.T("mailingListUnsubscription.subject", "organization", organizationName), textBody, htmlBody, nil
}

func (p *Presenter) RenderMailingListNews(ctx context.Context, organizationName string, newsTitle string, newsBody string, compliancePageURL string, unsubscribeURL string) (subject string, textBody string, htmlBody *string, err error) {
	vars, err := p.getOrganizationVariables(organizationName)
	if err != nil {
		return "", "", nil, fmt.Errorf("cannot get common variables: %w", err)
	}

	data := struct {
		*CommonVariables
		OrganizationName  string
		NewsTitle         string
		NewsBody          string
		CompliancePageURL string
		UnsubscribeURL    string
	}{
		CommonVariables:   vars,
		OrganizationName:  organizationName,
		NewsTitle:         newsTitle,
		NewsBody:          newsBody,
		CompliancePageURL: compliancePageURL,
		UnsubscribeURL:    unsubscribeURL,
	}

	textBody, htmlBody, err = renderEmail(mailingListUpdatesTextTemplate, mailingListUpdatesHTMLTemplate, data)
	if err != nil {
		return "", "", nil, err
	}

	return fmt.Sprintf("%s – %s", organizationName, newsTitle), textBody, htmlBody, nil
}

func renderEmail(textTemplate *texttemplate.Template, htmlTemplate *htmltemplate.Template, data any) (textBody string, htmlBody *string, err error) {
	var textBuf bytes.Buffer
	if err := textTemplate.Execute(&textBuf, data); err != nil {
		return "", nil, fmt.Errorf("cannot execute text template: %w", err)
	}

	textBody = textBuf.String()

	var htmlBuf bytes.Buffer
	if err := htmlTemplate.Execute(&htmlBuf, data); err != nil {
		return "", nil, fmt.Errorf("cannot execute html template: %w", err)
	}

	htmlBodyStr := htmlBuf.String()
	htmlBody = &htmlBodyStr

	return textBody, htmlBody, nil
}
