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

package emails_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/packages/emails"
	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

type renderedEmail struct {
	subject string
	text    string
	html    string
}

var (
	placeholderPattern  = regexp.MustCompile(`\{\{(\w+)\}\}`)
	pluralSuffixPattern = regexp.MustCompile(`_(zero|one|two|few|many|other)$`)

	pluralFormNames = map[plural.Form]string{
		plural.Zero:  "zero",
		plural.One:   "one",
		plural.Two:   "two",
		plural.Few:   "few",
		plural.Many:  "many",
		plural.Other: "other",
	}
)

func readCatalog(t *testing.T, locale emails.Locale) map[string]string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("_locales", string(locale)+".json"))
	require.NoError(t, err)

	var tree map[string]any
	require.NoError(t, json.Unmarshal(data, &tree))

	messages := make(map[string]string)

	var flatten func(prefix string, tree map[string]any)

	flatten = func(prefix string, tree map[string]any) {
		for name, value := range tree {
			if group, ok := value.(map[string]any); ok {
				flatten(prefix+name+".", group)

				continue
			}

			messages[prefix+name] = value.(string)
		}
	}
	flatten("", tree)

	return messages
}

// placeholdersByKey groups plural forms under their base key.
func placeholdersByKey(messages map[string]string) map[string][]string {
	byKey := make(map[string][]string)

	for key, message := range messages {
		base := pluralSuffixPattern.ReplaceAllString(key, "")

		names := byKey[base]
		if names == nil {
			names = []string{}
		}

		for _, match := range placeholderPattern.FindAllStringSubmatch(message, -1) {
			// Some forms spell the number out, such as the Arabic dual.
			if match[1] != "count" && !slices.Contains(names, match[1]) {
				names = append(names, match[1])
			}
		}

		slices.Sort(names)
		byKey[base] = names
	}

	return byKey
}

func integerPluralForms(locale emails.Locale) []string {
	var forms []string

	for n := range 201 {
		form := pluralFormNames[plural.Cardinal.MatchPlural(language.Make(string(locale)), n, 0, 0, 0, 0)]
		if !slices.Contains(forms, form) {
			forms = append(forms, form)
		}
	}

	return forms
}

func renderEveryEmail(t *testing.T, locale emails.Locale) map[string]renderedEmail {
	t.Helper()

	const (
		url          = "https://app.example.com/x"
		organization = "Acme & Co"
	)

	var (
		ctx       = t.Context()
		deadline  = time.Date(2026, time.December, 30, 0, 0, 0, 0, time.UTC)
		presenter = emails.NewPresenter("https://app.example.com", "Jane", locale)
		rendered  = make(map[string]renderedEmail)
		documents []emails.DocumentSummary
		tasks     []emails.TaskSummary
		fileNames []string
	)

	for i := range 8 {
		documents = append(documents, emails.DocumentSummary{Title: "Access", Type: "POLICY", URL: url})
		tasks = append(tasks, emails.TaskSummary{ID: fmt.Sprint(i), Title: "Rotate keys", URL: url, Deadline: &deadline})
		fileNames = append(fileNames, "report.pdf")
	}

	add := func(name string) func(string, string, *string, error) {
		return func(subject string, text string, html *string, err error) {
			require.NoError(t, err, name)
			require.NotNil(t, html, name)
			rendered[name] = renderedEmail{subject: subject, text: text, html: *html}
		}
	}

	add("confirm email")(presenter.RenderConfirmEmail(ctx, "/a", "token"))
	add("password reset")(presenter.RenderPasswordReset(ctx, "/a", "token"))
	add("invitation")(presenter.RenderInvitation(ctx, "/a", "token", organization))
	add("document approval")(presenter.RenderDocumentApproval(ctx, url, organization, documents, url))
	add("document signing")(presenter.RenderDocumentSigning(ctx, url, organization, documents, url))
	add("task assigned")(presenter.RenderTaskAssigned(ctx, url, organization, tasks, url))
	add("task mentioned")(presenter.RenderTaskMentioned(ctx, url, organization, tasks, url))
	add("task due")(presenter.RenderTaskDue(ctx, url, organization, tasks, tasks, url))
	add("document export")(presenter.RenderDocumentExport(ctx, url))
	add("framework export")(presenter.RenderFrameworkExport(ctx, url))
	add("audit log export")(presenter.RenderLogExport(ctx, url, false))
	add("SCIM event export")(presenter.RenderLogExport(ctx, url, true))
	add("compliance portal access")(presenter.RenderCompliancePortalAccess(ctx, organization))
	add("document access rejected")(presenter.RenderCompliancePortalDocumentAccessRejected(ctx, fileNames, organization))
	add("magic link")(presenter.RenderMagicLink(ctx, "/a", "token", 15*time.Minute, organization))
	add("certificate")(presenter.RenderElectronicSignatureCertificate(ctx, "NDA", "", ""))
	add("mailing list subscription")(presenter.RenderMailingListSubscription(ctx, organization, url, url))
	add("mailing list unsubscription")(presenter.RenderMailingListUnsubscription(ctx, organization))
	add("mailing list news")(presenter.RenderMailingListNews(ctx, organization, "News", "Body", url, url))
	add("notification digest")(
		presenter.RenderNotificationDigest(
			ctx,
			emails.NotificationDigestOrganization{
				Name:       organization,
				Signatures: documents,
				Approvals:  documents,
				Tasks:      tasks,
				DueTasks:   tasks,
			},
			url,
		),
	)

	return rendered
}

func TestCatalogs_MatchEnglish(t *testing.T) {
	t.Parallel()

	english := placeholdersByKey(readCatalog(t, emails.LocaleEnglish))

	for _, locale := range emails.Locales() {
		t.Run(string(locale), func(t *testing.T) {
			t.Parallel()

			messages := readCatalog(t, locale)
			assert.Equal(t, english, placeholdersByKey(messages))

			for key, message := range messages {
				assert.NotEmpty(t, strings.TrimSpace(message), key)
			}
		})
	}
}

func TestCatalogs_CoverEveryPluralForm(t *testing.T) {
	t.Parallel()

	var pluralKeys []string

	for key := range readCatalog(t, emails.LocaleEnglish) {
		if base, ok := strings.CutSuffix(key, "_other"); ok {
			pluralKeys = append(pluralKeys, base)
		}
	}

	require.NotEmpty(t, pluralKeys)

	for _, locale := range emails.Locales() {
		t.Run(string(locale), func(t *testing.T) {
			t.Parallel()

			messages := readCatalog(t, locale)

			for _, key := range pluralKeys {
				for _, form := range integerPluralForms(locale) {
					assert.Contains(t, messages, key+"_"+form)
				}
			}
		})
	}
}

func TestPresenter_RendersEveryEmailInEveryLocale(t *testing.T) {
	t.Parallel()

	english := renderEveryEmail(t, emails.LocaleEnglish)

	for _, locale := range emails.Locales() {
		t.Run(string(locale), func(t *testing.T) {
			t.Parallel()

			direction := "ltr"
			if locale == emails.LocaleArabic {
				direction = "rtl"
			}

			for name, email := range renderEveryEmail(t, locale) {
				content := email.subject + email.text + email.html

				assert.NotContains(t, content, "{{", name)
				assert.NotContains(t, content, "ZgotmplZ", name)
				assert.Contains(t, email.html, fmt.Sprintf(`<html dir="%s" lang="%s">`, direction, locale), name)

				if locale == emails.LocaleEnglish {
					continue
				}

				assert.NotEqual(t, english[name].text, email.text, name)

				// The organization writes this subject.
				if name != "mailing list news" {
					assert.NotEqual(t, english[name].subject, email.subject, name)
				}
			}
		})
	}
}

func TestPresenter_UsesPluralFormsOfTheLocale(t *testing.T) {
	t.Parallel()

	// An email lists this many items and counts the others.
	const listedItems = 3

	tests := []struct {
		locale emails.Locale
		count  int
		want   string
	}{
		{locale: emails.LocaleEnglish, count: 1, want: "+ 1 more task"},
		{locale: emails.LocaleEnglish, count: 2, want: "+ 2 more tasks"},
		{locale: emails.LocalePolish, count: 1, want: "+ jeszcze 1 zadanie"},
		{locale: emails.LocalePolish, count: 3, want: "+ jeszcze 3 zadania"},
		{locale: emails.LocalePolish, count: 5, want: "+ jeszcze 5 zadań"},
		{locale: emails.LocalePolish, count: 22, want: "+ jeszcze 22 zadania"},
		{locale: emails.LocaleArabic, count: 3, want: "+ 3 مهام أخرى"},
		{locale: emails.LocaleJapanese, count: 1, want: "+ 他 1 件のタスク"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %d", tt.locale, tt.count), func(t *testing.T) {
			t.Parallel()

			_, text, _, err := emails.NewPresenter("https://app.example.com", "Jane", tt.locale).
				RenderTaskAssigned(
					t.Context(),
					"https://app.example.com",
					"Acme",
					make([]emails.TaskSummary, listedItems+tt.count),
					"",
				)
			require.NoError(t, err)
			assert.Contains(t, text, tt.want+"\n")
		})
	}
}

func TestPresenter_FormatsDatesInTheLocale(t *testing.T) {
	t.Parallel()

	deadline := time.Date(2026, time.December, 30, 0, 0, 0, 0, time.UTC)
	tasks := []emails.TaskSummary{{ID: "1", Title: "Rotate keys", Deadline: &deadline}}

	tests := []struct {
		locale emails.Locale
		want   string
	}{
		{locale: emails.LocaleEnglish, want: "Due Dec 30, 2026"},
		{locale: emails.LocaleFrench, want: "Échéance : 30 déc. 2026"},
		{locale: emails.LocaleJapanese, want: "期限：2026年12月30日"},
	}

	for _, tt := range tests {
		t.Run(string(tt.locale), func(t *testing.T) {
			t.Parallel()

			_, _, html, err := emails.NewPresenter("https://app.example.com", "Jane", tt.locale).
				RenderTaskDue(t.Context(), "https://app.example.com", "Acme", tasks, nil, "")
			require.NoError(t, err)
			require.NotNil(t, html)
			assert.Contains(t, *html, tt.want)
		})
	}
}

func TestPresenter_EscapesValuesInTranslatedMessages(t *testing.T) {
	t.Parallel()

	const organization = `<img src=x> {{name}}`

	subject, text, html, err := emails.NewPresenter("https://app.example.com", "Jane", emails.LocaleFrench).
		RenderInvitation(t.Context(), "/a", "token", organization)
	require.NoError(t, err)
	require.NotNil(t, html)

	assert.Contains(t, subject, organization)
	assert.Contains(t, text, organization)
	assert.NotContains(t, *html, "<img src=x>")
	assert.Contains(t, *html, "&lt;img src=x&gt; {{name}}")
}

func TestPresenter_RenderElectronicSignatureCertificate(t *testing.T) {
	t.Parallel()

	presenter := emails.NewPresenter("https://app.example.com", "Jane", emails.LocaleFrench)

	t.Run("translates the default subject and document type", func(t *testing.T) {
		t.Parallel()

		subject, text, _, err := presenter.RenderElectronicSignatureCertificate(t.Context(), "NDA", "", "")
		require.NoError(t, err)
		assert.Contains(t, subject, "Accord de confidentialité")
		assert.Contains(t, text, "Accord de confidentialité")
	})

	t.Run("keeps a custom subject and document name", func(t *testing.T) {
		t.Parallel()

		subject, text, _, err := presenter.RenderElectronicSignatureCertificate(t.Context(), "NDA", "Acme NDA", "Signed!")
		require.NoError(t, err)
		assert.Equal(t, "Signed!", subject)
		assert.Contains(t, text, "Acme NDA")
	})
}

func TestMatchLocale(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		preferences []*string
		want        emails.Locale
	}{
		{name: "nothing", want: emails.LocaleEnglish},
		{name: "nil and empty", preferences: []*string{nil, new("")}, want: emails.LocaleEnglish},
		{name: "short tag", preferences: []*string{new("fr")}, want: emails.LocaleFrench},
		{name: "region", preferences: []*string{new("pt-BR")}, want: emails.LocalePortuguese},
		{name: "underscore", preferences: []*string{new("de_DE")}, want: emails.LocaleGerman},
		{name: "script", preferences: []*string{new("zh-Hant-TW")}, want: emails.LocaleChinese},
		{name: "first supported preference", preferences: []*string{new("fr"), new("de")}, want: emails.LocaleFrench},
		{name: "unsupported falls through", preferences: []*string{new("fi"), new("de")}, want: emails.LocaleGerman},
		{name: "free text falls through", preferences: []*string{new("French (France)"), new("de")}, want: emails.LocaleGerman},
		{name: "accept-language header", preferences: []*string{new("fi,sv;q=0.8,en;q=0.9")}, want: emails.LocaleEnglish},
		{name: "accept-language by quality", preferences: []*string{new("en;q=0.5,es-MX;q=0.9")}, want: emails.LocaleSpanish},
		{name: "wildcard", preferences: []*string{new("*")}, want: emails.LocaleEnglish},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, emails.MatchLocale(tt.preferences...))
		})
	}
}
