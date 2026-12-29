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

// probod-bootstrap generates a probod configuration from environment variables.
package main

import (
	"flag"
	"fmt"
	"os"

	"go.probo.inc/probo/pkg/bootstrap"
	"go.probo.inc/probo/pkg/probodconfig"
)

var (
	version string = "unknown"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) > 0 && args[0] == "exec" {
		return runExec(args[1:])
	}

	return runWrite(args)
}

func runWrite(args []string) int {
	fs := flag.NewFlagSet("probod-bootstrap", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	outputPath := fs.String("output", "/etc/probod/config.yml", "output path for the generated config file")
	format := fs.String("format", "yaml", "output format for the generated config file (yaml or json)")
	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	if *showVersion {
		fmt.Println(version)
		return 0
	}

	configFormat, err := parseFormat(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	cfg, err := buildConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	if err := bootstrap.WriteConfig(cfg, *outputPath, configFormat); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	fmt.Printf("Configuration file generated at: %s\n", *outputPath)

	return 0
}

func runExec(args []string) int {
	flagArgs, commandArgs, err := splitExecArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	fs := flag.NewFlagSet("probod-bootstrap exec", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	format := fs.String("format", "yaml", "config format written to the child stdin (yaml or json)")
	fs.String("output", "", "not valid in exec mode")

	if err := fs.Parse(flagArgs); err != nil {
		return 1
	}

	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "error: unexpected argument %q\n", fs.Arg(0))
		return 1
	}

	outputSet := false

	fs.Visit(
		func(f *flag.Flag) {
			if f.Name == "output" {
				outputSet = true
			}
		},
	)

	if outputSet {
		fmt.Fprintf(os.Stderr, "error: -output cannot be used with exec\n")
		return 1
	}

	if len(commandArgs) == 0 {
		fmt.Fprintf(os.Stderr, "error: exec requires a command after --\n")
		return 1
	}

	command := commandArgs[0]

	childArgs := commandArgs[1:]
	if err := bootstrap.RejectChildConfigFlags(childArgs); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	configFormat, err := parseFormat(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	cfg, err := buildConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	data, err := bootstrap.MarshalConfig(cfg, configFormat)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	code, err := bootstrap.Exec(command, childArgs, data, os.Environ())

	clear(data)

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)

		if code == 0 {
			return 1
		}
	}

	return code
}

func splitExecArgs(args []string) ([]string, []string, error) {
	for i, arg := range args {
		if arg == "--" {
			return args[:i], args[i+1:], nil
		}
	}

	return nil, nil, fmt.Errorf("exec requires a command after --")
}

func parseFormat(format string) (bootstrap.Format, error) {
	switch format {
	case "yaml":
		return bootstrap.FormatYAML, nil
	case "json":
		return bootstrap.FormatJSON, nil
	default:
		return "", fmt.Errorf("unsupported format %q, must be yaml or json", format)
	}
}

func buildConfig() (*probodconfig.FullConfig, error) {
	builder := bootstrap.NewBuilder(bootstrap.NewResolver(nil))
	return builder.Build()
}
