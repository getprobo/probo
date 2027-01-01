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

package emails

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/feature/plural"
	"golang.org/x/text/language"
)

type (
	// Locale is a supported email language, as the short tag stored on
	// Identity.Locale.
	Locale string

	// MessageParts is a message cut around one placeholder, so a template can
	// put markup where the placeholder was.
	MessageParts struct {
		Before string
		After  string
	}

	catalog map[string]string
)

const (
	LocaleEnglish    Locale = "en"
	LocaleFrench     Locale = "fr"
	LocaleArabic     Locale = "ar"
	LocaleGerman     Locale = "de"
	LocaleSpanish    Locale = "es"
	LocaleIndonesian Locale = "id"
	LocaleItalian    Locale = "it"
	LocaleJapanese   Locale = "ja"
	LocaleKorean     Locale = "ko"
	LocaleDutch      Locale = "nl"
	LocalePolish     Locale = "pl"
	LocalePortuguese Locale = "pt"
	LocaleSwedish    Locale = "sv"
	LocaleTurkish    Locale = "tr"
	LocaleUkrainian  Locale = "uk"
	LocaleChinese    Locale = "zh"
)

const (
	pluralOtherSuffix              = "_other"
	placeholderOpen                = "{{"
	placeholderClose               = "}}"
	documentTypeKeyPrefix          = "documentTypes."
	signatureDocumentTypeKeyPrefix = "signatureDocumentTypes."
)

var (
	//go:embed _locales/*.json
	catalogFiles embed.FS

	catalogs = mustLoadCatalogs()

	pluralSuffixes = map[plural.Form]string{
		plural.Zero:  "_zero",
		plural.One:   "_one",
		plural.Two:   "_two",
		plural.Few:   "_few",
		plural.Many:  "_many",
		plural.Other: pluralOtherSuffix,
	}
)

func Locales() []Locale {
	return []Locale{
		LocaleEnglish,
		LocaleFrench,
		LocaleArabic,
		LocaleGerman,
		LocaleSpanish,
		LocaleIndonesian,
		LocaleItalian,
		LocaleJapanese,
		LocaleKorean,
		LocaleDutch,
		LocalePolish,
		LocalePortuguese,
		LocaleSwedish,
		LocaleTurkish,
		LocaleUkrainian,
		LocaleChinese,
	}
}

// MatchLocale returns the locale of the first preference that names a
// supported language, or English. A preference is a language tag or an
// Accept-Language header value. Values that do not parse are skipped, because
// identity providers can send free text.
func MatchLocale(preferences ...*string) Locale {
	for _, preference := range preferences {
		if preference == nil {
			continue
		}

		tags, _, err := language.ParseAcceptLanguage(*preference)
		if err != nil {
			continue
		}

		for _, tag := range tags {
			base, _, _ := tag.Raw()

			if locale := Locale(base.String()); slices.Contains(Locales(), locale) {
				return locale
			}
		}
	}

	return LocaleEnglish
}

func (l Locale) isRightToLeft() bool {
	return l == LocaleArabic
}

func (l Locale) lookup(key string) (string, bool) {
	if message, ok := catalogs[l][key]; ok {
		return message, true
	}

	message, ok := catalogs[LocaleEnglish][key]

	return message, ok
}

// translate resolves key and fills its placeholders from args, which
// alternates placeholder names and values.
func (l Locale) translate(key string, args ...any) string {
	message, ok := l.lookup(key)
	if !ok {
		return key
	}

	return interpolate(message, args...)
}

func (l Locale) translatePlural(key string, count int, args ...any) string {
	form := plural.Cardinal.MatchPlural(language.Make(string(l)), count, 0, 0, 0, 0)

	suffix := pluralSuffixes[form]
	if _, ok := catalogs[l][key+suffix]; !ok {
		suffix = pluralOtherSuffix
	}

	return l.translate(key+suffix, append([]any{"count", count}, args...)...)
}

func (l Locale) translateParts(key string, placeholder string, args ...any) MessageParts {
	message, ok := l.lookup(key)
	if !ok {
		return MessageParts{Before: key}
	}

	before, after, _ := strings.Cut(message, placeholderOpen+placeholder+placeholderClose)

	return MessageParts{
		Before: interpolate(before, args...),
		After:  interpolate(after, args...),
	}
}

// formatDate formats a calendar day stored at midnight UTC. A nil date is
// empty.
func (l Locale) formatDate(date *time.Time) string {
	if date == nil {
		return ""
	}

	day := date.UTC()

	return l.translate(
		"common.date",
		"day", day.Day(),
		"month", l.translate("common.months."+strconv.Itoa(int(day.Month()))),
		"year", day.Year(),
	)
}

func (l Locale) documentTypeLabel(documentType string) string {
	if label, ok := l.lookup(documentTypeKeyPrefix + documentType); ok {
		return label
	}

	return documentType
}

func (l Locale) signatureDocumentTypeLabel(documentType string) string {
	if label, ok := l.lookup(signatureDocumentTypeKeyPrefix + documentType); ok {
		return label
	}

	return l.documentTypeLabel(documentType)
}

func interpolate(message string, args ...any) string {
	pairs := make([]string, 0, len(args))

	for i := 0; i+1 < len(args); i += 2 {
		pairs = append(
			pairs,
			fmt.Sprintf("%s%v%s", placeholderOpen, args[i], placeholderClose),
			fmt.Sprint(args[i+1]),
		)
	}

	return strings.NewReplacer(pairs...).Replace(message)
}

func mustLoadCatalogs() map[Locale]catalog {
	loaded := make(map[Locale]catalog, len(Locales()))

	for _, locale := range Locales() {
		data, err := catalogFiles.ReadFile(path.Join("_locales", string(locale)+".json"))
		if err != nil {
			panic(fmt.Errorf("cannot read email catalog %q: %w", locale, err))
		}

		var tree map[string]any
		if err := json.Unmarshal(data, &tree); err != nil {
			panic(fmt.Errorf("cannot parse email catalog %q: %w", locale, err))
		}

		messages := make(catalog)
		flattenCatalog(messages, "", tree)
		loaded[locale] = messages
	}

	return loaded
}

func flattenCatalog(messages catalog, prefix string, tree map[string]any) {
	for name, value := range tree {
		switch value := value.(type) {
		case string:
			messages[prefix+name] = value
		case map[string]any:
			flattenCatalog(messages, prefix+name+".", value)
		default:
			panic(fmt.Errorf("email catalog entry %q is neither a message nor a group", prefix+name))
		}
	}
}
