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

package commentlint

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type (
	// Baseline maps an area to the number of comment findings (excuses
	// and suspected tautologies left from before the check existed) it
	// may hold. Areas absent from the baseline may hold none.
	Baseline map[string]int

	// AreaDelta is an area whose finding count differs from the
	// baseline.
	AreaDelta struct {
		Area     string
		Baseline int
		Current  int
	}

	// LineRange is an inclusive range of 1-based line numbers.
	LineRange struct {
		Start int
		End   int
	}
)

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// ListFiles returns the files tracked by git under root, minus excluded
// paths.
func ListFiles(root string) ([]string, error) {
	out, err := git(root, "ls-files", "-z")
	if err != nil {
		return nil, fmt.Errorf("cannot list files: %w", err)
	}

	var files []string

	for f := range strings.SplitSeq(string(out), "\x00") {
		if f != "" && !Excluded(f) {
			files = append(files, f)
		}
	}

	return files, nil
}

// ScanRepo scans every tracked file under root whose path starts with
// one of prefixes, or every file when prefixes is empty.
func ScanRepo(root string, prefixes []string) ([]Comment, error) {
	files, err := ListFiles(root)
	if err != nil {
		return nil, err
	}

	var out []Comment

	for _, f := range files {
		if !hasPrefix(f, prefixes) {
			continue
		}

		src, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			if os.IsNotExist(err) || isDir(filepath.Join(root, f)) {
				continue
			}

			return nil, fmt.Errorf("cannot read %s: %w", f, err)
		}

		comments, err := Scan(f, src)
		if err != nil {
			return nil, err
		}

		out = append(out, comments...)
	}

	return out, nil
}

// Count returns the number of comment findings per area.
func Count(comments []Comment) Baseline {
	counts := Baseline{}

	for _, c := range comments {
		if c.Finding() != "" {
			counts[Area(c.File)]++
		}
	}

	return counts
}

// LoadBaseline reads a baseline file.
func LoadBaseline(path string) (Baseline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read baseline: %w", err)
	}

	b := Baseline{}
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("cannot decode baseline: %w", err)
	}

	return b, nil
}

// Save writes the baseline with sorted keys, dropping empty areas.
func (b Baseline) Save(path string) error {
	clean := Baseline{}

	for area, n := range b {
		if n > 0 {
			clean[area] = n
		}
	}

	data, err := json.MarshalIndent(clean, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode baseline: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("cannot write baseline: %w", err)
	}

	return nil
}

// Total returns the sum of all area counts.
func (b Baseline) Total() int {
	total := 0
	for _, n := range b {
		total += n
	}

	return total
}

// Compare returns the areas whose current count is above and below the
// baseline, sorted by area.
func Compare(current, baseline Baseline) (increased, decreased []AreaDelta) {
	areas := map[string]bool{}
	for a := range current {
		areas[a] = true
	}

	for a := range baseline {
		areas[a] = true
	}

	sorted := make([]string, 0, len(areas))
	for a := range areas {
		sorted = append(sorted, a)
	}

	sort.Strings(sorted)

	for _, a := range sorted {
		d := AreaDelta{Area: a, Baseline: baseline[a], Current: current[a]}

		switch {
		case d.Current > d.Baseline:
			increased = append(increased, d)
		case d.Current < d.Baseline:
			decreased = append(decreased, d)
		}
	}

	return increased, decreased
}

// AddedLines returns, per file, the line ranges that the working tree
// adds or changes relative to rev.
func AddedLines(root, rev string) (map[string][]LineRange, error) {
	out, err := git(root, "diff", "-U0", "--no-color", "--no-ext-diff", "--no-renames", rev, "--")
	if err != nil {
		return nil, fmt.Errorf("cannot diff against %s: %w", rev, err)
	}

	ranges := map[string][]LineRange{}
	file := ""
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)

	for sc.Scan() {
		line := sc.Text()

		switch {
		case strings.HasPrefix(line, "+++ "):
			file = strings.TrimPrefix(strings.TrimPrefix(line, "+++ "), "b/")
		case strings.HasPrefix(line, "@@"):
			m := hunkRe.FindStringSubmatch(line)
			if m == nil || file == "" {
				continue
			}

			start, _ := strconv.Atoi(m[1])
			count := 1

			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}

			if count > 0 {
				ranges[file] = append(ranges[file], LineRange{Start: start, End: start + count - 1})
			}
		}
	}

	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("cannot read diff: %w", err)
	}

	return ranges, nil
}

// Touches reports whether c overlaps one of ranges.
func (c Comment) Touches(ranges []LineRange) bool {
	for _, r := range ranges {
		if c.Start <= r.End && r.Start <= c.End {
			return true
		}
	}

	return false
}

func git(root string, args ...string) ([]byte, error) {
	var stderr bytes.Buffer

	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}

	return out, nil
}

func hasPrefix(file string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}

	for _, p := range prefixes {
		p = strings.TrimSuffix(strings.TrimPrefix(p, "./"), "/...")
		if file == p || strings.HasPrefix(file, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}

	return false
}

func isDir(path string) bool {
	fi, err := os.Stat(path)

	return err == nil && fi.IsDir()
}
