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

package testutil

import (
	"fmt"
	"io"
	"net"
	"runtime"
)

// forwardStandardHTTPS relays port 443 to the compliance portal listener.
// probod fetches portal CIMD documents from their canonical URL, which has no
// port.
func forwardStandardHTTPS() error {
	addr := "127.0.0.1:443"
	if runtime.GOOS == "darwin" {
		// macOS only lets unprivileged processes bind low ports on all interfaces.
		addr = ":443"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot listen on %s (see contrib/claude/e2e.md): %w", addr, err)
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go relay(conn, compliancePortalHTTPSAddr)
		}
	}()

	return nil
}

func relay(conn net.Conn, target string) {
	defer func() { _ = conn.Close() }()

	upstream, err := net.Dial("tcp", target)
	if err != nil {
		return
	}

	defer func() { _ = upstream.Close() }()

	go func() {
		_, _ = io.Copy(upstream, conn)
		_ = upstream.Close()
	}()

	_, _ = io.Copy(conn, upstream)
}
