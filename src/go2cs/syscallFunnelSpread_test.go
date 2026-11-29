// syscallFunnelSpread_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a spread argument into a syscall funnel: `syscall.SyscallN(cb, args...)`. The funnel
// interception (convSyscallFunnelCall, syscallKeepAliveAnalysis.go) renders each argument itself
// rather than through convExprList, and it dropped the call's `...`, so the slice reached the
// variadic `uintptr` parameter as one argument: `syscall.SyscallN(cb, args)`, CS1503
// (`slice<uintptr>` to `uintptr`). Found 2026-11-28 by the NewCallback arity row, whose helper
// builds the argument list at run time and spreads it.
//
// The fixture is cross-targeted to windows/amd64 because SyscallN is the only variadic funnel and
// it exists only there. Both controls are the shapes the interception exists for and must keep:
// a pointer-derived argument still routes through its keepalive temp, and a call with no spread
// still renders no spread operator.
//
// A spread of untyped nil, `syscall.SyscallN(cb, nil...)`, joined 2026-11-29: the funnel wrote the nil as
// `default` and appended the spread operator, `default.ꓸꓸꓸ`, which does not compile (BOARD 2026-11-28).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const syscallFunnelSpreadGo = `package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// POSITIVE - the argument list is built at run time and spread into the funnel.
func spread(cb uintptr, args []uintptr) uintptr {
	r, _, _ := syscall.SyscallN(cb, args...)
	return r
}

// POSITIVE - a spread of untyped nil: the variadic parameter takes a nil slice, as with no arguments.
func spreadNil(cb uintptr) uintptr {
	r, _, _ := syscall.SyscallN(cb, nil...)
	return r
}

// CONTROL - a pointer-derived argument, no spread: the keepalive temp, and no spread operator.
func pointer(cb uintptr, buf []byte) uintptr {
	r, _, _ := syscall.SyscallN(cb, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return r
}

func main() {
	fmt.Println(spread(0, []uintptr{1, 2}), spreadNil(0), pointer(0, make([]byte, 8)))
}
`

func TestSyscallFunnelSpreadArgument(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/funnelspread\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), syscallFunnelSpreadGo)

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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "funnelspread", "main.cs")), "\r\n", "\n")

	if body := emittedFunction(t, mainCs, "spread"); !strings.Contains(body, "syscall.SyscallN(cb, args."+EllipsisOperator+")") {
		t.Errorf("the spread argument must keep its spread operator, `args.%s`:\n%s", EllipsisOperator, body)
	}

	// A spread of untyped nil is the nil slice of the parameter's type, as `[]uintptr(nil)` converts; a bare
	// `default` gives the spread operator no type (CS8716 on `default.ꓸꓸꓸ`).
	if body := emittedFunction(t, mainCs, "spreadNil"); !strings.Contains(body, "syscall.SyscallN(cb, slice<uintptr>(default)."+EllipsisOperator+")") {
		t.Errorf("a spread of untyped nil must pass the parameter's nil slice, `slice<uintptr>(default).%s`:\n%s", EllipsisOperator, body)
	}

	body := emittedFunction(t, mainCs, "pointer")

	if !strings.Contains(body, "(uintptr)ᴋ") {
		t.Errorf("a pointer-derived funnel argument must still route through its keepalive temp:\n%s", body)
	}

	if strings.Contains(body, EllipsisOperator) {
		t.Errorf("a funnel call with no spread must render no spread operator:\n%s", body)
	}
}
