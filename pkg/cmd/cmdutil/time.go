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

package cmdutil

import (
	"errors"
	"time"
)

// FormatTime parses an RFC3339 timestamp and returns a human-friendly
// local representation. If parsing fails it returns the raw string.
func FormatTime(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}

	return t.Local().Format("Jan 02, 2006 15:04 MST")
}

// FormatUTCDay parses an RFC3339 timestamp and returns its UTC calendar
// day. If parsing fails it returns the raw string.
func FormatUTCDay(raw string) string {
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return raw
		}
	}

	return parsed.UTC().Format(time.DateOnly)
}

// NormalizeDay reads a flag value for a Datetime field that keeps only the
// calendar day: a day (YYYY-MM-DD) or an RFC3339 timestamp. It returns
// midnight UTC of the day as written, so the offset of a timestamp cannot
// move the day.
func NormalizeDay(value string) (string, error) {
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		day := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)

		return day.Format(time.RFC3339), nil
	}

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return "", errors.New("use YYYY-MM-DD or RFC3339")
	}

	return parsed.UTC().Format(time.RFC3339), nil
}
