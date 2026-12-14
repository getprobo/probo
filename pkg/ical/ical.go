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

package ical

import (
	"strings"
	"time"
	"unicode/utf8"
)

const defaultProdID = "-//Probo//Probo//EN"

type (
	Calendar struct {
		ProdID string
		Name   string
		Events []Event
	}

	Event struct {
		UID         string
		Start       time.Time
		End         time.Time
		Summary     string
		Description string
	}
)

func (c *Calendar) Marshal(now time.Time) []byte {
	prodID := c.ProdID
	if prodID == "" {
		prodID = defaultProdID
	}

	dtstamp := now.UTC().Format("20060102T150405Z")

	lines := []string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:" + escapeText(prodID),
		"CALSCALE:GREGORIAN",
		"METHOD:PUBLISH",
	}

	if c.Name != "" {
		lines = append(lines, "X-WR-CALNAME:"+escapeText(c.Name))
	}

	for _, event := range c.Events {
		end := event.End
		if end.IsZero() || end.Before(event.Start) {
			end = event.Start
		}

		lines = append(
			lines,
			"BEGIN:VEVENT",
			"UID:"+escapeText(event.UID),
			"DTSTAMP:"+dtstamp,
			"DTSTART;VALUE=DATE:"+formatDate(event.Start),
			"DTEND;VALUE=DATE:"+formatDateNextDay(end),
			"SUMMARY:"+escapeText(event.Summary),
			"DESCRIPTION:"+escapeText(event.Description),
			"END:VEVENT",
		)
	}

	lines = append(lines, "END:VCALENDAR")

	var b strings.Builder
	for _, line := range lines {
		b.WriteString(foldLine(line))
		b.WriteString("\r\n")
	}

	return []byte(b.String())
}

func formatDate(t time.Time) string {
	return t.UTC().Format("20060102")
}

func formatDateNextDay(t time.Time) string {
	utc := t.UTC()
	next := time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC)

	return next.Format("20060102")
}

func escapeText(text string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		"\r\n", `\n`,
		"\r", `\n`,
		"\n", `\n`,
		`;`, `\;`,
		`,`, `\,`,
	)

	return r.Replace(text)
}

// RFC 5545 section 3.1 limits content lines to 75 octets.
func foldLine(line string) string {
	if len(line) <= 75 {
		return line
	}

	var b strings.Builder

	currentBytes := 0
	maxBytes := 75

	for _, r := range line {
		rLen := utf8.RuneLen(r)

		if currentBytes+rLen > maxBytes {
			b.WriteString("\r\n ")

			currentBytes = 0

			// Continuation lines start with a single space octet.
			maxBytes = 74
		}

		b.WriteRune(r)

		currentBytes += rLen
	}

	return b.String()
}
