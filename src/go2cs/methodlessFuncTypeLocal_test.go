// methodlessFuncTypeLocal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a `:=` local (and a `_ =` discard) initialized from a method group whose signature matches
// a METHODLESS named func type of the package. Go types the local with the UNNAMED signature, so it
// keeps the structural delegate (`var expR = expandRef;`), never the named one: naming it gave the
// local the wrong identity, and before every defined func type had its own delegate it named a type
// that did not exist (CS0246 at Go 1.26's internal/runtime/gc/scan tests, `expR :=
// scan.ExpandReference` beside `type expandFunc func(...)`). Passing the local to a parameter of the
// named type converts it as Go does (NilSafeDelegateConversion).
//
// Control: a SELF-REFERENTIAL func type (`type stateFn func(*lexer) stateFn`) does not collapse and
// keeps its named delegate, which the state-machine reassignment `state = state(l)` needs.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMethodlessFuncTypeNameNeverTypesALocal(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/inlinefunctype\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "strings"

// Methodless and naming no func type: its own delegate; a local from a matching method group stays unnamed.
type expandFunc func(n int, out *int)

type upperFunc func(string) string

// Self-referential: keeps its named delegate.
type stateFn func(*lexer) stateFn

type lexer struct{ n int }

func expandRef(n int, out *int) { *out = n * 2 }

func lexText(l *lexer) stateFn {
	l.n++
	if l.n > 2 {
		return nil
	}
	return lexText
}

func useExpand(f expandFunc) int {
	var x int
	f(3, &x)
	return x
}

func main() {
	expR := expandRef
	var got int
	expR(2, &got)

	up := strings.ToUpper
	_ = expandRef

	state := lexText
	l := &lexer{}
	for state != nil {
		state = state(l)
	}

	println(got, useExpand(expR), up("a"), l.n)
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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	output := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "inlinefunctype", "main.cs"))

	// Each methodless func type is declared as its own delegate.
	for _, decl := range []string{"internal delegate void expandFunc(", "internal delegate @string upperFunc("} {
		if !strings.Contains(output, decl) {
			t.Errorf("expected the delegate declaration %q:\n%s", decl, output)
		}
	}

	// The method-group locals keep the unnamed type Go gives them.
	for _, local := range []string{"var expR = expandRef;", "var up = strings.ToUpper;"} {
		if !strings.Contains(output, local) {
			t.Errorf("expected the method-group local typed structurally (%q):\n%s", local, output)
		}
	}

	// The unnamed local reaches the named parameter through the nil-safe conversion.
	if want := "useExpand(builtin.NilSafeDelegateConversion<expandFunc, Action<nint, ж<nint>>>(expR))"; !strings.Contains(output, want) {
		t.Errorf("expected the unnamed local converted to the named parameter (%q):\n%s", want, output)
	}

	// The self-referential control keeps its named delegate for the method-group local.
	if !strings.Contains(output, "stateFn state = ") {
		t.Errorf("expected the state-machine local declared with its named delegate (`stateFn state = …`):\n%s", output)
	}
}

// A named func type WITH a method is no different: Go still types a `:=` local from a matching method
// value or function with the UNNAMED signature. Naming it made %T and a type switch see NF and left
// `var f func() int = tg`, `[]func() int{tg}` and `NF(tg).Peek()` uncompilable (CS0029, CS1503).
// The same holds for a signature that names another func type (`type Middleware func(handler) handler`). Controls: a
// self-referential func type with a method, and two func types that lead back to each other, keep their named delegate.
func TestMethodValueLocalTakesTheUnnamedDelegate(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/methodfunctype\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type NF func() int

func (f NF) Peek() int { return f() + 100 }

type counter struct{ n int }

func (c counter) Get() int { return c.n }

func seven() int { return 7 }

func useNF(f NF) int { return f.Peek() }

type lexer struct{ n int }

type stateFn func(*lexer) stateFn

func (s stateFn) Name() string { return "state" }

func lexText(l *lexer) stateFn {
	l.n++
	if l.n > 2 {
		return nil
	}
	return lexText
}

type handler func(int) string

type Middleware func(handler) handler

func (m Middleware) Name() string { return "middleware" }

func loud(h handler) handler { return h }

type ping func(*lexer) pong

type pong func(*lexer) ping

func pingStart(l *lexer) pong { return nil }

func main() {
	mw := loud
	pp := pingStart
	_, _ = mw, pp
	c := counter{4}
	tg := c.Get
	var f func() int = tg
	fs := []func() int{tg}
	sv := seven

	state := lexText
	l := &lexer{}
	for state != nil {
		state = state(l)
	}

	println(f(), fs[0](), NF(tg).Peek(), useNF(tg), sv(), l.n)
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

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	output := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "methodfunctype", "main.cs"))

	// The method-value and function locals keep the unnamed type Go gives them.
	for _, local := range []string{"var tg = () => cʗ1.Get();", "var sv = seven;"} {
		if !strings.Contains(output, local) {
			t.Errorf("expected the local typed structurally (%q):\n%s", local, output)
		}
	}

	// The unnamed local reaches NF, as a conversion and as an argument, through the nil-safe conversion.
	if want := "useNF(builtin.NilSafeDelegateConversion<NF, Func<nint>>(tg))"; !strings.Contains(output, want) {
		t.Errorf("expected the unnamed local converted to the named parameter (%q):\n%s", want, output)
	}

	if !strings.Contains(output, "stateFn state = ") {
		t.Errorf("expected the state-machine local declared with its named delegate (`stateFn state = …`):\n%s", output)
	}

	// A signature that names another func type, not itself, is written structurally too; one that leads back to
	// itself through another func type keeps the named delegate.
	if !strings.Contains(output, "var mw = loud;") {
		t.Errorf("expected the Middleware-shaped local typed structurally (`var mw = loud;`):\n%s", output)
	}

	if !strings.Contains(output, "ping pp = pingStart;") {
		t.Errorf("expected the mutually recursive local declared with its named delegate (`ping pp = pingStart;`):\n%s", output)
	}
}
