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

// probod-bootstrap generates probod configuration and migrates encrypted data.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/bootstrap"
	"go.probo.inc/probo/pkg/encryptionmigration"
	"go.probo.inc/probo/pkg/probodconfig"
	"sigs.k8s.io/yaml"
)

var (
	version string = "unknown"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "encryption" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		err := runEncryption(ctx, os.Args[2:], os.Stdout)

		stop()

		if err != nil {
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

func runEncryption(ctx context.Context, args []string, output io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: probod-bootstrap encryption <export-calendar-secret|verify|migrate> -cfg-file <path>")
	}

	flags := flag.NewFlagSet("encryption", flag.ContinueOnError)
	path := flags.String("cfg-file", "", "probod YAML or JSON configuration")

	var secretPath, destination string

	switch args[0] {
	case "export-calendar-secret":
		flags.StringVar(&secretPath, "out", "", "new file for the legacy calendar signing secret")
	case "migrate":
		flags.StringVar(&destination, "to", "", "target backend: kms or local")
	case "verify":
	default:
		return errors.New("unknown encryption command")
	}

	if err := flags.Parse(args[1:]); err != nil {
		return fmt.Errorf("cannot parse encryption options: %w", err)
	}

	if flags.NArg() != 0 || *path == "" {
		return errors.New("expected -cfg-file and no positional arguments")
	}

	data, err := os.ReadFile(*path)
	if err != nil {
		return fmt.Errorf("cannot read config: %w", err)
	}
	defer clear(data)

	var full probodconfig.FullConfig
	if err := yaml.Unmarshal(data, &full); err != nil {
		return errors.New("cannot decode probod configuration")
	}

	cfg := &full.Probod
	if args[0] == "export-calendar-secret" {
		if secretPath == "" || cfg.EncryptionKey == "" {
			return errors.New("export requires -out and a configuration with a legacy key")
		}

		_, secret, err := cfg.LoadEncryption(ctx)
		if err != nil {
			return fmt.Errorf("cannot derive calendar signing secret: %w", err)
		}

		return writeCalendarSecret(secretPath, secret)
	}

	toKMS := cfg.EncryptionBackend == probodconfig.EncryptionKMSWrite
	if !toKMS && cfg.EncryptionBackend != probodconfig.EncryptionLocalWrite {
		return errors.New("migration and verification require kms-write or local-write mode")
	}

	if args[0] == "migrate" && destination+"-write" != cfg.EncryptionBackend {
		return errors.New("set -to kms or -to local to match the configured writer")
	}

	if cfg.Pg.Addr == "" || cfg.Pg.Database == "" {
		return errors.New("configuration must explicitly set pg.addr and pg.database")
	}

	backend, _, err := cfg.LoadEncryption(ctx)
	if err != nil {
		return fmt.Errorf("cannot initialize encryption: %w", err)
	}

	cfg.Pg.PoolSize = 1
	cfg.Pg.MinPoolSize = 0
	cfg.Pg.Debug = false

	db, err := pg.NewClient(cfg.Pg.Options(pg.WithApplicationName("probod-encryption-migration"))...)
	if err != nil {
		return errors.New("cannot initialize migration database connection")
	}
	defer db.Close()

	stats, err := encryptionmigration.Run(ctx, db, backend, toKMS, args[0] == "verify")

	_, outputErr := fmt.Fprintf(
		output,
		"scanned=%d migrated=%d pending=%d conflicts=%d\n",
		stats.Scanned,
		stats.Migrated,
		stats.Pending,
		stats.Conflicts,
	)

	if err != nil {
		return fmt.Errorf("cannot complete encryption pass: %w", err)
	}

	if outputErr != nil {
		return fmt.Errorf("cannot write migration statistics: %w", outputErr)
	}

	if stats.Conflicts > 0 || stats.Pending > 0 {
		return errors.New("migration incomplete: rerun migration and verify before removing either backend")
	}

	return nil
}

func writeCalendarSecret(path, value string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("cannot create signing secret file: %w", err)
	}

	if _, err := f.WriteString(value); err != nil {
		_ = f.Close()
		return fmt.Errorf("cannot write signing secret: %w", err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("cannot close signing secret file: %w", err)
	}

	return nil
}
