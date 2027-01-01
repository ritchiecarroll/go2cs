// handOwnSocketClose_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Go 1.26 closes the temporary sockets of syscall.LoadConnectEx and of internal/syscall/windows.loadWSASendRecvMsg with
// CloseHandle. Winsock then keeps its record of the handle number, and a duplicated socket that later gets that number reads
// it: net.FileListener fails with "getsockname: An invalid argument was supplied" (Go's issue 75282). Both bodies are
// hand-owned here and call closesocket, as later Go does. The fault needs a handle number to come back, so no run of Go's own
// tests shows it each time; this reads the sources instead.
func TestHandOwnedSocketsAreClosedWithClosesocket(t *testing.T) {
	opened := regexp.MustCompile(`\bvar \((\w+), \w+\) = (?:\w+\.)?(?:Socket|WSASocket)\(`)
	closed := 0

	for _, path := range []string{
		filepath.Join("..", "core", "syscall", "windows", "zsyscall_windows_wsa_impl.cs"),
		filepath.Join("..", "core", "internal", "syscall", "windows", "windows", "syscall_windows_impl.cs"),
	} {
		source, err := os.ReadFile(path)

		if err != nil {
			t.Fatal(err)
		}

		var code strings.Builder
		inBlockComment := false

		for _, line := range strings.Split(string(source), "\n") {
			code.WriteString(stripCSharpComments(line, &inBlockComment) + "\n")
		}

		sockets := opened.FindAllStringSubmatch(code.String(), -1)

		if len(sockets) == 0 {
			t.Errorf("%s opens no socket: this guard reads nothing there", path)
		}

		for _, socket := range sockets {
			name := regexp.QuoteMeta(socket[1])

			if regexp.MustCompile(`\bCloseHandle\(` + name + `\)`).MatchString(code.String()) {
				t.Errorf("%s closes the socket %s with CloseHandle; use Closesocket (Go's issue 75282)", path, socket[1])
			}

			closed += len(regexp.MustCompile(`\bClosesocket\(`+name+`\)`).FindAllString(code.String(), -1))
		}
	}

	if closed != 2 {
		t.Errorf("%d sockets are closed with Closesocket, want 2", closed)
	}
}
