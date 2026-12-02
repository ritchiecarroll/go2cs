// addressDerefFieldOperand_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizeDerefFieldAddressOperandsInLoad (addressDerefFieldOperand.go): a field selected off an explicit
// dereference on an address operand's path converts exactly as Go's implicit spelling of it does. Before it, `&(*r).c`
// on a pointer receiver was `r.Ꮡc` over the `this ref` value (CS8917), `&(*q).a[0]` was CS1061, and `&(*q).in.x`
// compiled to a box over a COPY of `q.in`, dropping the write. The parenthesized `*(r)` of the address-chain hunt's K5
// is the same operand, and its call form keeps K5's cure; a double pointer keeps its dereference. A base that is not
// a variable (a call, an index, another dereference) converts as its implicit twin does (the review of c7c20458cb).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAddressOfFieldOffExplicitDerefIsTheImplicitForm(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dereffield\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct {
	c  C
	a  [2]C
	in In
}

func (r *St) rStar()       { p := &(*r).c; p.Inc() }
func (r *St) rStarParen()  { p := &(*(r)).c; p.Inc() }
func (r *St) rStarNested() { p := &(*r).in.x; p.Inc() }
func (r *St) rStarElem()   { p := &(*(r)).a[1]; p.Inc() }
func (r *St) direct()      { (*(r)).c.Inc(); (*(r)).a[0].Inc() }

func qStarNested(q *St) { p := &(*q).in.x; p.Inc() }
func qStarElem(q *St)   { p := &(*(q)).a[0]; p.Inc() }

func ptrptr(pp **St) { p := &(*pp).c; p.Inc() }

// Bases that are not variables named by identifiers, each beside its implicit twin.
type Holder struct{ p *St }

var cs = &St{}

func cur() *St { return cs }

func viaDerefField(o *Holder)  { p := &(*(*o).p).in.x; p.Inc() }
func twinDerefField(o *Holder) { p := &o.p.in.x; p.Inc() }
func viaPtrPtr(pp **St)        { p := &(**pp).in.x; p.Inc() }
func twinPtrPtr(pp **St)       { p := &(*pp).in.x; p.Inc() }
func viaCall()                 { p := &(*cur()).in.x; p.Inc() }
func twinCall()                { p := &cur().in.x; p.Inc() }
func viaIndex(ps []*St)        { p := &(*ps[0]).in.x; p.Inc() }
func twinIndex(ps []*St)       { p := &ps[0].in.x; p.Inc() }
func viaCallElem()             { p := &(*cur()).a[0]; p.Inc() }
func twinCallElem()            { p := &cur().a[0]; p.Inc() }
func viaAddr()                 { s := St{}; p := &(*&s).in.x; p.Inc() }
func twinAddr()                { s := St{}; p := &s.in.x; p.Inc() }
func viaAddrParen()            { s := St{}; p := &(&s).in.x; p.Inc() }
func twinAddrParen()           { s := St{}; p := &s.in.x; p.Inc() }

func main() {
	s := &St{}
	s.rStar()
	s.rStarParen()
	s.rStarNested()
	s.rStarElem()
	s.direct()
	qStarNested(s)
	qStarElem(s)
	ptrptr(&s)
	viaDerefField(&Holder{p: s})
	twinDerefField(&Holder{p: s})
	viaPtrPtr(&s)
	twinPtrPtr(&s)
	viaCall()
	twinCall()
	viaIndex([]*St{s})
	twinIndex([]*St{s})
	viaCallElem()
	twinCallElem()
	viaAddr()
	twinAddr()
	viaAddrParen()
	twinAddrParen()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dereffield", "main.cs"))

	arms := []struct {
		function  string
		signature string // the method's receiver form, when it has one to hold
		want      string // the line the body must hold: the implicit form's
	}{
		{"rStar", "rStar(this ж<St> Ꮡr)", "var p = Ꮡr.Ꮡc;"},
		{"rStarParen", "rStarParen(this ж<St> Ꮡr)", "var p = Ꮡr.Ꮡc;"},
		{"rStarNested", "rStarNested(this ж<St> Ꮡr)", "var p = Ꮡr.Ꮡin.Ꮡx;"},
		{"rStarElem", "", "var p = Ꮡ(r.a, 1);"},
		{"qStarNested", "qStarNested(ж<St> q)", "var p = q.Ꮡin.Ꮡx;"},
		{"qStarElem", "qStarElem(ж<St> q)", "var p = q.at(St.Ꮡa, 0);"},
		// Controls: K5's call form keeps the receiver's ref value; a double pointer keeps its dereference.
		{"direct", "", "((r)).c.Inc();"},
		{"ptrptr", "", "var p = (pp).Ꮡc;"},
	}

	for _, arm := range arms {
		body := emittedFunctionBody(t, mainCs, arm.function)

		if !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}

		if arm.signature != "" && !strings.Contains(mainCs, arm.signature) {
			t.Errorf("%s: want the signature %q", arm.function, arm.signature)
		}

		// The copy box over a dereferenced value, and the `.Value` read off the `this ref` one.
		for _, never := range []string{"Ꮡ((", ".Value"} {
			if strings.Contains(body, never) {
				t.Errorf("%s: %q in\n%s", arm.function, never, body)
			}
		}
	}

	// A base that is not a variable named by identifiers (the review of c7c20458cb, FOUND 1): a field reached through
	// another dereference, a dereferenced double pointer, a call, an index, an element off a call, a dereferenced
	// address, and an explicit address, `(&s).in.x`, whose implicit spelling boxed a copy too.
	// Each converts to its implicit twin's line, never a box over a copy.
	for _, base := range []string{"DerefField", "PtrPtr", "Call", "Index", "CallElem", "Addr", "AddrParen"} {
		explicit := addressLine(t, emittedFunctionBody(t, mainCs, "via"+base))
		implicit := addressLine(t, emittedFunctionBody(t, mainCs, "twin"+base))

		if explicit != implicit || strings.Contains(explicit, "Ꮡ((") {
			t.Errorf("via%s: the explicit form's address %q is not its implicit twin's %q", base, explicit, implicit)
		}
	}
}

// addressLine returns the `var p = ...;` line of an emitted body.
func addressLine(t *testing.T, body string) string {
	t.Helper()

	for _, line := range strings.Split(body, "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "var p = ") || strings.HasPrefix(line, "ref var p = ") {
			return line
		}
	}

	t.Fatalf("no `var p = ` line in\n%s", body)
	return ""
}
