// addressParenRecvDeref_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the receiver-deref shortcut's scope (convStarExpr, addressSelectsOffParenRecvDeref). A parenthesized pointer
// receiver dereferenced, `*(r)`, renders as the receiver's `this ref` value, so `(*(r)).c.Inc()` and `(*(r))[1].Inc()`
// bind in place (the address-chain hunt's K5). Inside an address operand that selects a field off it, `&(*(r)).c`,
// the address falls to the `Ꮡ(value)` box, and the shortcut there boxed a COPY of `*r`: it compiled and dropped the
// write, where before it the base was `(r).Value`, a loud CS1061. A cure must not turn a loud form silent (P3,
// 2026-12-02 050322Z, SHOULD-FIX 1). The address forms of this family are a Known issue of their own; this test holds
// that they stay loud, and that K5's call form keeps its cure.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAddressOfFieldOffParenthesizedReceiverDerefStaysLoud(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/parenrecv\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type St struct {
	c C
	a [2]C
}

func (r *St) field()  { p := &(*(r)).c; p.Inc() }
func (r *St) elem()   { p := &(*(r)).a[1]; p.Inc() }
func (r *St) direct() { (*(r)).c.Inc(); (*(r)).a[0].Inc() }

func main() {
	s := &St{}
	s.field()
	s.elem()
	s.direct()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "parenrecv", "main.cs"))

	arms := []struct {
		function string
		want     string // the line the body must hold
		never    string // the silent copy box
	}{
		{"field", "var p = Ꮡ(((r).Value)).Ꮡc;", "Ꮡ(((r))).Ꮡc"},
		{"elem", "var p = Ꮡ((r).Value).a.at<C>(1);", "Ꮡ((r)).a"},
		// Control: K5's call form keeps the receiver's ref value.
		{"direct", "((r)).c.Inc();", "(r).Value"},
	}

	for _, arm := range arms {
		body := emittedFunctionBody(t, mainCs, arm.function)

		if !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}

		if strings.Contains(body, arm.never) {
			t.Errorf("%s: %q is a box over a copy of *r (or loses K5's cure) in\n%s", arm.function, arm.never, body)
		}
	}
}
