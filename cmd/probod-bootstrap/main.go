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

// probod-bootstrap generates a probod configuration file from environment variables.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"go.probo.inc/probo/pkg/bootstrap"
	"go.probo.inc/probo/pkg/probodconfig"
	"sigs.k8s.io/yaml"
)

var (
	version string = "unknown"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "encryption" {
		if err := runEncryption(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		return
	}

	outputPath := flag.String("output", "/etc/probod/config.yml", "output path for the generated config file")
	format := flag.String("format", "yaml", "output format for the generated config file (yaml or json)")
	showVersion := flag.Bool("version", false, "print version and exit")

	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	var configFormat bootstrap.Format

	switch *format {
	case "yaml":
		configFormat = bootstrap.FormatYAML
	case "json":
		configFormat = bootstrap.FormatJSON
	default:
		fmt.Fprintf(os.Stderr, "error: unsupported format %q, must be yaml or json\n", *format)
		os.Exit(1)
	}

	builder := bootstrap.NewBuilder(bootstrap.NewResolver(nil))

	cfg, err := builder.Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := bootstrap.WriteConfig(cfg, *outputPath, configFormat); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Configuration file generated at: %s\n", *outputPath)
}

func runEncryption(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "export-calendar-secret":
			return exportCalendarSecret(args[1:])
		}
	}

	return errors.New("unknown encryption command")
}

func exportCalendarSecret(args []string) error {
	flags := flag.NewFlagSet("export-calendar-secret", flag.ContinueOnError)
	path := flags.String("cfg-file", "", "probod YAML or JSON configuration")
	out := flags.String("out", "", "new file for the current calendar signing secret")

	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("cannot parse export options: %w", err)
	}

	if flags.NArg() != 0 || *path == "" || *out == "" {
		return errors.New("export requires -cfg-file and -out and no positional arguments")
	}

	cfg, err := readConfig(*path)
	if err != nil {
		return err
	}

	secret, err := cfg.CalendarSigningSecret()
	if err != nil {
		return fmt.Errorf("cannot determine calendar signing secret: %w", err)
	}

	return writeCalendarSecret(*out, secret)
}

func readConfig(path string) (*probodconfig.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config: %w", err)
	}
	defer clear(data)

	var full probodconfig.FullConfig
	if err := yaml.Unmarshal(data, &full); err != nil {
		return nil, errors.New("cannot decode probod configuration")
	}

	return &full.Probod, nil
}

func writeCalendarSecret(path, value string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("cannot create signing secret file: %w", err)
	}

	if _, err := f.WriteString(value); err != nil {
		_ = f.Close()
		_ = os.Remove(path)

		return fmt.Errorf("cannot write signing secret: %w", err)
	}

	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("cannot close signing secret file: %w", err)
	}

	return nil
}
