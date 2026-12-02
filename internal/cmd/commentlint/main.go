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

// Command commentlint enforces the FTR:/FIX: comment tags on Go and
// non-JavaScript files with a per-area ratchet.
//
//	commentlint check [-baseline file] [-diff rev]
//	commentlint update [-baseline file] [-allow-increase]
//	commentlint list [-all] [path...]
//	commentlint dump [path...]
//	commentlint verify -rev rev
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.probo.inc/probo/internal/commentlint"
)

const defaultBaseline = "internal/commentlint/baseline.json"

var errFailed = errors.New("comment check failed")

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error

	switch os.Args[1] {
	case "check":
		err = check(os.Args[2:])
	case "update":
		err = update(os.Args[2:])
	case "list":
		err = list(os.Args[2:])
	case "dump":
		err = dump(os.Args[2:])
	case "verify":
		err = verify(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		if !errors.Is(err, errFailed) {
			fmt.Fprintln(os.Stderr, "commentlint:", err)
		}

		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(
		os.Stderr,
		`usage: commentlint <command> [flags]

commands:
  check   fail when an area has more untagged comments than the baseline,
          when the baseline is above the current count, or (with -diff)
          when a changed line holds an untagged comment
  update  rewrite the baseline from the current tree
  list    print untagged comments, optionally under the given paths
  dump    print every comment as JSON lines, optionally under the given paths
  verify  check that files modified since -rev changed only in comments`,
	)
}

func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	baselinePath := fs.String("baseline", defaultBaseline, "baseline file")
	rev := fs.String("diff", "", "also reject untagged comments on lines changed since this revision")
	_ = fs.Parse(args)

	comments, err := commentlint.ScanRepo(".", nil)
	if err != nil {
		return err
	}

	baseline, err := commentlint.LoadBaseline(*baselinePath)
	if err != nil {
		return err
	}

	current := commentlint.Count(comments)
	increased, decreased := commentlint.Compare(current, baseline)
	failed := false

	for _, d := range increased {
		failed = true

		fmt.Printf("%s: %d untagged comments, baseline allows %d\n", d.Area, d.Current, d.Baseline)
	}

	for _, d := range decreased {
		failed = true

		fmt.Printf("%s: %d untagged comments, baseline still allows %d; lower it with `make comments-baseline`\n", d.Area, d.Current, d.Baseline)
	}

	if *rev != "" {
		added, err := commentlint.AddedLines(".", *rev)
		if err != nil {
			return err
		}

		for _, c := range comments {
			if c.Untagged() && c.Touches(added[c.File]) {
				failed = true

				fmt.Printf("%s:%d: changed comment needs a FTR: or FIX: tag: %s\n", c.File, c.Start, firstLine(c.Text))
			}
		}
	}

	if failed {
		fmt.Println("\nTag each comment that documents a non-obvious decision with FTR: and each known shortcut with FIX:,")
		fmt.Println("and delete comments that restate the code. See .claude/skills/delete-comment/SKILL.md.")

		return errFailed
	}

	fmt.Printf("commentlint: %d untagged comments within the baseline\n", current.Total())

	return nil
}

func update(args []string) error {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	baselinePath := fs.String("baseline", defaultBaseline, "baseline file")
	allowIncrease := fs.Bool("allow-increase", false, "allow areas to go above the previous baseline")
	_ = fs.Parse(args)

	comments, err := commentlint.ScanRepo(".", nil)
	if err != nil {
		return err
	}

	current := commentlint.Count(comments)

	if previous, err := commentlint.LoadBaseline(*baselinePath); err == nil && !*allowIncrease {
		increased, _ := commentlint.Compare(current, previous)
		for _, d := range increased {
			fmt.Printf("%s: %d untagged comments, baseline allows %d\n", d.Area, d.Current, d.Baseline)
		}

		if len(increased) > 0 {
			fmt.Println("\nThe baseline only goes down. Tag or delete the new comments, or pass -allow-increase.")

			return errFailed
		}
	}

	if err := current.Save(*baselinePath); err != nil {
		return err
	}

	fmt.Printf("commentlint: baseline set to %d untagged comments in %d areas\n", current.Total(), len(current))

	return nil
}

func list(args []string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	all := fs.Bool("all", false, "include tagged and exempt comments")
	_ = fs.Parse(args)

	comments, err := commentlint.ScanRepo(".", fs.Args())
	if err != nil {
		return err
	}

	for _, c := range comments {
		switch {
		case c.Untagged():
			fmt.Printf("%s:%d: %s\n", c.File, c.Start, firstLine(c.Text))
		case *all:
			fmt.Printf("%s:%d: [%s%s] %s\n", c.File, c.Start, c.Tag, c.Exempt, firstLine(c.Text))
		}
	}

	return nil
}

func dump(args []string) error {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	_ = fs.Parse(args)

	comments, err := commentlint.ScanRepo(".", fs.Args())
	if err != nil {
		return err
	}

	enc := json.NewEncoder(os.Stdout)
	for _, c := range comments {
		if err := enc.Encode(c); err != nil {
			return fmt.Errorf("cannot encode comment: %w", err)
		}
	}

	return nil
}

func verify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	rev := fs.String("rev", "", "revision to compare the working tree against")
	_ = fs.Parse(args)

	if *rev == "" {
		return errors.New("verify needs -rev")
	}

	res, err := commentlint.Verify(".", *rev)
	if err != nil {
		return err
	}

	for _, f := range res.Changed {
		fmt.Printf("%s: code changed, not only comments\n", f)
	}

	fmt.Printf(
		"commentlint: %d files changed only in comments, %d changed code, %d skipped (no scanner for their language)\n",
		len(res.Checked),
		len(res.Changed),
		len(res.Skipped),
	)

	if len(res.Changed) > 0 {
		return errFailed
	}

	return nil
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")

	return strings.TrimSpace(line)
}
