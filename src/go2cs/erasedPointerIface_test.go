// erasedPointerIface_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the interface boundary for an ERASED pointer-core type parameter (`[T any, P interface{ *T }]`, or
// `[P *T, T any]`): P renders as ж<T>, so a P value crossing into an interface crosses as the box with the pointer's
// typed-nil mark, `p.OrTypedNil()`, exactly as a plain `*T` parameter does. The boundary sites tested the Go type for
// a *types.Pointer, so P took the type-parameter arm instead, `(p).OrTypedNilOf()` over the parameter's VALUE alias:
// the interface held the struct value (`%T` read main.ev, an assertion back to the pointer failed), and the alias it
// forced NRE'd on a nil P. One plain `*T` twin rides along: a conversion `any(p)` rendered the value alias under the
// pointer's mark (CS0411).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestErasedPointerCoreIntoInterfaceIsTheBox(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/erasedptriface\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type ev struct{ n int }

func (p *ev) String() string { return fmt.Sprint("ev", p.n) }

func typeOf(x any) string { return fmt.Sprintf("%T", x) }

func same(x, y any) bool { return x == y }

func anyType[T any, P interface{ *T }](p P) string      { return typeOf(p) }
func anyTypeBare[P *T, T any](p P) string               { return typeOf(p) }
func anySame[T any, P interface{ *T }](p P, w any) bool { return same(p, w) }
func viaVariadic[T any, P interface{ *T }](p P) string  { return fmt.Sprint(p) }
func viaReturn[T any, P interface{ *T }](p P) any       { return p }
func viaAssign[T any, P interface{ *T }](p P) string    { var x any = p; return typeOf(x) }
func viaConv[T any, P interface{ *T }](p P) string      { return typeOf(any(p)) }
func viaCmp[T any, P interface{ *T }](p P, w any) bool  { return p == w }
func viaElt[T any, P interface{ *T }](p P) string       { return typeOf([]any{p}[0]) }
func viaKey[T any, P interface{ *T }](p P) int          { return map[any]int{p: 1}[p] }
func viaSend[T any, P interface{ *T }](p P) string      { c := make(chan any, 1); c <- p; return typeOf(<-c) }
func viaDeref[T any, P interface{ *T }](p P) string     { _ = *p; return typeOf(p) }
func viaConvT(p *ev) string                             { return typeOf(any(p)) }
func viaLocal[T any, P interface{ *T }](p P) string     { q := p; return typeOf(q) + typeOf(any(q)) }
func viaCall[T any, P interface{ *T }](p P) string      { return typeOf(id(p)) }
func id[T any, P interface{ *T }](p P) P                { return p }
func viaLocalPtr[T any, P interface{ *T }](p P) string  { q := p; return typeOf(id(q)) }
func viaField[T any, P interface{ *T }](p P) string     { return typeOf(struct{ v any }{p}.v) }
func viaMapVal[T any, P interface{ *T }](p P) string    { return typeOf(map[int]any{1: p}[1]) }
func viaAssign2[T any, P interface{ *T }](p P) string   { var x any; x = p; return typeOf(x) }
func anyAppend[T any, P interface{ *T }](p P) []any     { return append([]any{}, p) }

// Type-parameter slots are not interfaces: P (or U) is the pointer itself there, with no typed-nil mark.
func byVal[U any](u U) U                                { return u }
func tpAssign[T any, P interface{ *T }](p P) P          { q := p; var z P; z = q; return z }
func tpAppend[T any, P interface{ *T }](p P) []P        { q := p; var rp []P; rp = append(rp, p, q); return rp }
func tpByVal[T any, P interface{ *T }](p P) P           { q := p; return byVal(q) }
func tpByValParam[T any, P interface{ *T }](p P) P      { return byVal(p) }
func tpAssignT(lp *ev) *ev                              { var z *ev; z = lp; return byVal(z) }
func tpAssignParam[T any, P interface{ *T }](p P) P     { var z P; z = p; return z }

func main() {
	v := &ev{n: 1}
	fmt.Println(anyType(v), anyTypeBare(v), anySame(v, any(v)), viaVariadic(v), typeOf(viaReturn(v)), viaAssign(v))
	fmt.Println(viaConv(v), viaCmp(v, any(v)), viaElt(v), viaKey(v), viaSend(v), viaDeref(v), viaConvT(v))
	fmt.Println(viaLocal(v), viaCall(v), viaLocalPtr(v), viaField(v), viaMapVal(v), viaAssign2(v), anyAppend(v))
	fmt.Println(tpAssign(v), tpAppend(v), tpByVal(v), tpByValParam(v), tpAssignT(v), tpAssignParam(v))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "erasedptriface", "main.cs"))

	arms := []struct {
		function string
		want     string // the pointer's box under the pointer's typed-nil mark
	}{
		{"anyType", "typeOf(p.OrTypedNil())"},
		{"anyTypeBare", "typeOf(p.OrTypedNil())"},
		{"anySame", "same(p.OrTypedNil(), w)"},
		{"viaVariadic", "fmt.Sprint(p.OrTypedNil())"},
		{"viaReturn", "return p.OrTypedNil();"},
		{"viaAssign", "any x = p.OrTypedNil();"},
		{"viaConv", "typeOf((any)p.OrTypedNil())"},
		{"viaCmp", "AreEqual(p.OrTypedNil(), w)"},
		{"viaElt", "slice<any>([p.OrTypedNil()])"},
		{"viaKey", "[p.OrTypedNil()] = 1"},
		{"viaSend", "c.ᐸꟷ(p.OrTypedNil())"},
		{"viaDeref", "typeOf(Ꮡp.OrTypedNil())"},
		{"viaConvT", "typeOf((any)p.OrTypedNil())"},
		{"viaLocal", "typeOf(q.OrTypedNil()) + typeOf((any)q.OrTypedNil())"},
		{"viaCall", "typeOf(id<T>(p).OrTypedNil())"},
		{"viaLocalPtr", "typeOf(id<T>(q).OrTypedNil())"},
		{"viaField", "p.OrTypedNil()"},
		{"viaMapVal", "[1] = p.OrTypedNil()"},
		{"viaAssign2", "x = p.OrTypedNil();"},
		{"anyAppend", "p.OrTypedNil())"},
	}

	for _, arm := range arms {
		body := erasedFunctionBody(t, mainCs, arm.function)

		if !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}

		// The type-parameter arm over the value alias, and an alias forced only by it.
		if strings.Contains(body, "OrTypedNilOf") {
			t.Errorf("%s: the type-parameter arm in\n%s", arm.function, body)
		}

		if arm.function != "viaDeref" && strings.Contains(body, "DerefOrNull") {
			t.Errorf("%s: a value alias in\n%s", arm.function, body)
		}
	}

	// A type-parameter slot takes the pointer bare, as the plain `*T` twin does: no typed-nil mark of either kind.
	slots := []struct {
		function string
		want     string
	}{
		{"tpAssign", "z = q;"},
		{"tpAppend", "rp = append(rp, p, q);"},
		{"tpByVal", "return byVal(q);"},
		{"tpByValParam", "return byVal(p);"},
		{"tpAssignT", "z = lp;"},
		{"tpAssignParam", "z = p;"},
	}

	for _, slot := range slots {
		body := erasedFunctionBody(t, mainCs, slot.function)

		if !strings.Contains(body, slot.want) {
			t.Errorf("%s: want %q in\n%s", slot.function, slot.want, body)
		}

		if strings.Contains(body, "DerefOrNull") {
			t.Errorf("%s: a value alias in a type-parameter slot\n%s", slot.function, body)
		}

		if strings.Contains(body, "OrTypedNil") {
			t.Errorf("%s: a typed-nil mark in a type-parameter slot\n%s", slot.function, body)
		}
	}
}

// erasedFunctionBody returns a function's emitted text: its header (a generic one spells `name<T>(`) through the
// closing brace at the header's indent, or the header line alone when the body is on it.
func erasedFunctionBody(t *testing.T, mainCs string, name string) string {
	t.Helper()

	lines := strings.Split(strings.ReplaceAll(mainCs, "\r\n", "\n"), "\n")

	for i, line := range lines {
		if !strings.Contains(line, " "+name+"(") && !strings.Contains(line, " "+name+"<") {
			continue
		}

		if strings.HasSuffix(strings.TrimSpace(line), "}") {
			return line
		}

		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]

		for j := i + 1; j < len(lines); j++ {
			closesOnBodyLine := strings.HasPrefix(lines[j], indent+"{") && strings.HasSuffix(strings.TrimSpace(lines[j]), "}")

			if strings.HasPrefix(lines[j], indent+"}") || closesOnBodyLine {
				return strings.Join(lines[i:j+1], "\n")
			}
		}
	}

	t.Fatalf("no emitted function %q; emission:\n%s", name, mainCs)

	return ""
}
