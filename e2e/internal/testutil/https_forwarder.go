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
	"os"
)

// forwardStandardHTTPS relays port 443 to the compliance portal listener.
// probod fetches portal CIMD documents from their canonical URL, which has no
// port. Binding 443 needs privileges on Linux, so failure is only reported.
func forwardStandardHTTPS() {
	listener, err := net.Listen("tcp", ":443")
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2etest: cannot forward port 443 to the compliance portal: %v\n", err)

		return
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
