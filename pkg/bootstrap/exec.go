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

package bootstrap

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func FilterEnviron(environ []string) []string {
	filtered := make([]string, 0, len(environ))
	for _, entry := range environ {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "PROBOD_") {
			continue
		}

		filtered = append(filtered, entry)
	}

	return filtered
}

func RejectChildConfigFlags(args []string) error {
	for _, arg := range args {
		name := childFlagName(arg)
		if name == "cfg-file" || name == "cfg-stdin" {
			return fmt.Errorf("child argument %q is reserved; bootstrap injects -cfg-stdin", arg)
		}
	}

	return nil
}

func childFlagName(arg string) string {
	if !strings.HasPrefix(arg, "-") {
		return ""
	}

	name := strings.TrimLeft(arg, "-")
	name, _, _ = strings.Cut(name, "=")

	return name
}

func Exec(command string, args []string, config []byte, environ []string) (int, error) {
	path, err := exec.LookPath(command)
	if err != nil {
		return 1, fmt.Errorf("cannot find command %q: %w", command, err)
	}

	childArgs := append([]string{"-cfg-stdin"}, args...)
	cmd := exec.Command(path, childArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = FilterEnviron(environ)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return 1, fmt.Errorf("cannot open child stdin: %w", err)
	}

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return 1, fmt.Errorf("cannot start %q: %w", command, err)
	}

	sigCh := make(chan os.Signal, 1)

	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	done := make(chan struct{})

	go func() {
		for {
			select {
			case sig := <-sigCh:
				if cmd.Process != nil {
					_ = cmd.Process.Signal(sig)
				}
			case <-done:
				return
			}
		}
	}()

	_, writeErr := stdin.Write(config)

	clear(config)

	closeErr := stdin.Close()

	waitErr := cmd.Wait()

	close(done)

	code := childExitCode(cmd.ProcessState, waitErr)

	if writeErr != nil {
		return code, fmt.Errorf("cannot write config to child stdin: %w", writeErr)
	}

	if closeErr != nil {
		return code, fmt.Errorf("cannot close child stdin: %w", closeErr)
	}

	return code, nil
}
