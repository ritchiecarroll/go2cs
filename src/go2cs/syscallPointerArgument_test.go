// syscallPointerArgument_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the address of a POINTER variable in a system call's argument, `uintptr(unsafe.Pointer(&p))` with p a *T: the
// argument is p's box, whose number the call resolves (markSystemCallPointers, syscallKeepAliveAnalysis.go). The general
// form `@unsafe.Pointer.FromBox(Ꮡp)` is the address of the .NET reference itself, and Windows then stored a number over a
// live reference (issue 107). The row WindowsPointerOutArgument runs the calls; this test runs on every host.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const syscallPointerArgumentGo = `package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type sid struct{ Revision, Count byte }

type holder struct{ p *sid }

type caller struct{}

func (caller) Call(a ...uintptr) uintptr { return a[0] }

var proc = syscall.NewLazyDLL("advapi32.dll").NewProc("ConvertStringSidToSidW")

func funnel(cb uintptr) *sid {
	var p *sid
	syscall.SyscallN(cb, uintptr(unsafe.Pointer(&p)))
	return p
}

func lazy() *sid {
	var p *sid
	proc.Call(1, uintptr(unsafe.Pointer(&p)))
	return p
}

func found(dll *syscall.DLL) *sid {
	var h holder
	dll.MustFindProc("ConvertStringSidToSidW").Call(uintptr(unsafe.Pointer(&h.p)))
	return h.p
}

// CONTROL - no system call: a method of the same name on another type.
func other() uintptr {
	var p *sid
	return caller{}.Call(uintptr(unsafe.Pointer(&p)))
}

func main() {
	fmt.Println(funnel(0), lazy(), found(nil), other() != 0)
}
`

func TestSyscallPointerArgumentIsItsBox(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pointerargument\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), syscallPointerArgumentGo)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pointerargument", "main.cs")), "\r\n", "\n")

	for _, name := range []string{"funnel", "lazy", "found"} {
		if body := emittedFunction(t, mainCs, name); strings.Contains(body, "FromBox") || !strings.Contains(body, "(uintptr)") {
			t.Errorf("%s: the address of a pointer must reach the system call as its box:\n%s", name, body)
		}
	}

	if body := emittedFunction(t, mainCs, "other"); !strings.Contains(body, "FromBox(Ꮡp)") {
		t.Errorf("an ordinary call must keep the general form:\n%s", body)
	}
}
