// linknamePulls_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// linknameOpenedByGo reports whether Go's source opens target to a pull: a one-argument //go:linkname handle for it in its
// own package, or a two-argument directive that gives the name its body, in its own package, in the runtime, or in
// internal/bytealg, which holds the runtime's string comparison.
func linknameOpenedByGo(t *testing.T, goRoot string, target string) bool {
	t.Helper()

	pkgPath, symbol := target, ""

	// A method's name holds a dot of its own: net/http.serverHandler.ServeHTTP, go/types.(*Checker).infer.
	if slash := strings.LastIndex(target, "/"); strings.Contains(target[slash+1:], ".") {
		dot := slash + 1 + strings.Index(target[slash+1:], ".")
		pkgPath, symbol = target[:dot], target[dot+1:]
	}

	for _, dir := range []string{pkgPath, "runtime", "internal/bytealg"} {
		for _, file := range parseGoPackageDir(t, goRoot, dir) {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					fields := strings.Fields(comment.Text)

					if len(fields) < 2 || fields[0] != "//go:linkname" {
						continue
					}

					if len(fields) == 2 && dir == pkgPath && fields[1] == symbol || len(fields) == 3 && fields[2] == target {
						return true
					}
				}
			}
		}
	}

	return false
}

// TestLinknamePullBodies checks the two tables of linknamePulls.go against Go's source and the hand-owned C#: each name is
// one that Go opens, each is in one table alone, and each body is a public method of a hand-owned file, or one that the
// converter emits public because another package's push goes to it.
func TestLinknamePullBodies(t *testing.T) {
	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	if len(linknamePullBodies) == 0 || len(linknamePullRefusals) == 0 {
		t.Fatal("a table of linknamePulls.go is empty: this check has nothing to read")
	}

	targets := append(slices.Sorted(maps.Keys(linknamePullBodies)), slices.Sorted(maps.Keys(linknamePullRefusals))...)

	for _, target := range targets {
		if !linknameOpenedByGo(t, goRoot, target) {
			t.Errorf("%s: no //go:linkname in Go's source opens the name", target)
		}

		if linknameForwardTargets[target] {
			t.Errorf("%s: linknameForwardTargets has a row for it, which wins, so the row here is never read", target)
		}

		if _, refused := linknamePullRefusals[target]; refused && linknamePullBodies[target] != nil {
			t.Errorf("%s: the name has both a body and a reason that there is none", target)
		}
	}

	for target, bodies := range linknamePullBodies {
		if len(bodies) == 0 {
			t.Errorf("%s: the row names no body", target)
		}

		for signature, body := range bodies {
			pkgPath, function, ok := splitLastDot(body)

			switch {
			case !ok || !strings.HasPrefix(signature, "func("):
				t.Errorf("%s: %q -> %q is not a signature and a <pkgPath>.<func>", target, signature, body)
			case !linknamePushSources[body]:
				verifyHandOwnedForwardTarget(t, pkgPath, function)
			}
		}
	}

	if linknameOpenedByGo(t, goRoot, "runtime.mapassign_slow64") || linknameOpenedByGo(t, goRoot, "sync.runtime_NoSuchPush") {
		t.Error("a name that Go does not open was found, so the check above proves nothing")
	}
}

// TestLinknamePullSignature holds the spelling that linknamePullBodies is keyed by.
func TestLinknamePullSignature(t *testing.T) {
	const source = `package p

import (
	"runtime"
	"unsafe"
)

type iter struct {
	key, value unsafe.Pointer
	rest       [12]uintptr
}

type header struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

type own struct{ a, b int }

type frame = runtime.Frame

func plain()
func one(a, b uint32) uint32
func two(b []byte) (int64, error)
func words(t, m unsafe.Pointer, it *iter)
func slices(t unsafe.Pointer, dst, src header) int
func empty(v interface{}, w any)
func named(f *runtime.Frame, o *own) func()
func many(a ...int)
func alias(f *frame, l []frame)
`
	want := map[string]string{
		"plain":  "func()",
		"one":    "func(uint32, uint32) uint32",
		"two":    "func([]uint8) (int64, error)",
		"words":  "func(unsafe.Pointer, unsafe.Pointer, *mapiter)",
		"slices": "func(unsafe.Pointer, sliceheader, sliceheader) int",
		"empty":  "func(any, any)",
		"named":  "func(*runtime.Frame, *example.com/p.own) func()",
		"many":   "variadic func([]int)",
		"alias":  "func(*runtime.Frame, []runtime.Frame)",
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", source, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil), IgnoreFuncBodies: true, Error: func(error) {}}
	pkg, _ := config.Check("example.com/p", fset, []*ast.File{file}, nil)

	for name, spelling := range want {
		function, isFunc := pkg.Scope().Lookup(name).(*types.Func)

		if !isFunc {
			t.Errorf("%s: not a function", name)
			continue
		}

		if got := linknamePullSignature(function.Type().(*types.Signature)); got != spelling {
			t.Errorf("%s: linknamePullSignature is %q, want %q", name, got, spelling)
		}
	}
}

// TestRecurseLinknamePulls converts a module that pulls one name of each kind: one with a body of its own, one that a
// hand-owned body answers, one of these under another signature, one that forwards to its target under another signature,
// and one that .NET has nothing for. Then the forms of a pull: a directive in a block away from its declaration, a
// parameter that hides the name of the target's package, and variables, one of the target's type and one of another.
func TestRecurseLinknamePulls(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real -recurse converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pulls\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"database/sql"
	"database/sql/driver"
	"net"
	"net/http"
	"unsafe"
)

//go:linkname apart runtime.cheaprand
//go:linkname drivers database/sql.drivers

func apart() uint32

var drivers map[string]driver.Driver

//go:linkname writeBarrier runtime.writeBarrier
var writeBarrier uint32

//go:linkname overrideWrite runtime.overrideWrite
var overrideWrite func(fd uintptr, p unsafe.Pointer, n int32) int32

//go:linkname loopbackIP net.loopbackIP
func loopbackIP(net string) net.IP

//go:linkname parseBasicAuth net/http.parseBasicAuth
func parseBasicAuth(auth string) (username, password string, ok bool)

//go:linkname cheaprandn runtime.cheaprandn
func cheaprandn(n uint32) uint32

//go:linkname cheaprandn64 runtime.cheaprandn
func cheaprandn64(n uint64) uint64

//go:linkname cloneOrMakeHeader net/http.cloneOrMakeHeader
func cloneOrMakeHeader(hdr http.Header, extra int) http.Header

//go:linkname mapassign runtime.mapassign
func mapassign(t, m, k unsafe.Pointer) unsafe.Pointer

func main() {
	_, _, _ = parseBasicAuth("")
	_ = cheaprandn(1)
	_ = cheaprandn64(1)
	_ = cloneOrMakeHeader(nil, 0)
	_ = mapassign(nil, nil, nil)
	_ = apart() + writeBarrier
	overrideWrite = nil
	_ = loopbackIP("tcp")
	_ = len(drivers) + len(sql.Drivers())
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pulls", "main.cs"))

	for _, line := range []string{
		"= http.parseBasicAuth(auth);",
		"return go.runtime_package.GoLinknameCheaprandn(n);",
		"cheaprandn64 pulls runtime.cheaprandn through //go:linkname as func(uint64) uint64, and go2cs answers it as func(uint32) uint32",
		"cloneOrMakeHeader pulls net/http.cloneOrMakeHeader through //go:linkname as func(net/http.Header, int) net/http.Header, and go2cs answers it with another signature",
		"mapassign pulls runtime.mapassign through //go:linkname, and go2cs has no body for it: it returns the address of a map's entry",
		"return go.runtime_package.GoLinknameCheaprand();",
		"return go.net_package.loopbackIP(net);",
		"{ get => global::go.database.sql_package.drivers; set => global::go.database.sql_package.drivers = value; }",
		"{ get => throw panic(\"go2cs: overrideWrite pulls the variable runtime.overrideWrite through //go:linkname, and go2cs has none for it: what println",
		"{ get => throw panic(\"go2cs: writeBarrier pulls the variable runtime.writeBarrier through //go:linkname as uint32, and it is struct{",
	} {
		if !strings.Contains(mainCs, line) {
			t.Errorf("main.cs has no %q:\n%s", line, mainCs)
		}
	}
}
