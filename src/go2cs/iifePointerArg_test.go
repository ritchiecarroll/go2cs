// iifePointerArg_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards iifeArgsContext (iifeOperations.go): an immediately invoked function literal given the enclosing function's
// deref-aliased pointer parameter, or the method's direct-ж receiver, receives the box `Ꮡs`, as an ordinary call
// does. The literal's arguments took the default context, so they rendered the value alias `s`, which cannot bind the
// literal's `ж<St>` parameter (CS1503), with or without a shadowing parameter and with or without an address taken
// off the result. An interface parameter takes the ordinary interface arm (markInterfaceParamArg): the pointer crosses
// as its box with its typed-nil mark, a non-empty interface gets its adapter, and an untyped constant its Go type.
// The value alias there compiled and put the struct VALUE in the interface, so an assertion back failed silently.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestIIFEPointerParamArgumentIsTheBox(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/iifeptrarg\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type In struct{ x C }

type St struct {
	c  C
	in In
}

func shadow(s *St) int  { p := &func(s *St) *St { return s }(s).in.x; p.Inc(); return s.in.x.n }
func other(s *St) int   { p := &func(q *St) *St { return q }(s).in.x; p.Inc(); return s.in.x.n }
func plain(s *St) int   { func(q *St) { q.in.x.Inc() }(s); p := &s.in.x; p.Inc(); return s.in.x.n }
func (r *St) recv() int { p := &r.c; func(q *St) { q.c.Inc() }(r); p.Inc(); return r.c.n }

// Stability controls, not discriminators: a named local function already received the box, and a plain pointer
// local is the pointer itself. Both render the same with or without the fix (and under an always-mark edit); they
// pin that the fix leaves them alone.
func named(s *St) int { f := func(q *St) *St { return q }; p := &f(s).in.x; p.Inc(); return s.in.x.n }
func local() int      { s := &St{}; func(q *St) { q.in.x.Inc() }(s); return s.in.x.n }

type Sv struct{ n int }

func (s *Sv) String() string { return "Sv" }

func anyArg(p *Sv) bool    { p.n++; return func(x any) bool { _, ok := x.(*Sv); return ok }(p) }
func strArg(p *Sv) string  { p.n++; return func(x fmt.Stringer) string { return x.String() }(p) }
func (r *Sv) recvAny() bool { q := &r.n; *q++; return func(x any) bool { _, ok := x.(*Sv); return ok }(r) }
func constAny() string     { return func(x any) string { return fmt.Sprintf("%T", x) }(5) }
func nilAny() bool         { var p *Sv; return func(x any) bool { return x != nil }(p) }

func main() {
	_ = shadow(&St{})
	_ = other(&St{})
	_ = plain(&St{})
	_ = (&St{}).recv()
	_ = named(&St{})
	_ = local()
	_ = anyArg(&Sv{})
	_ = strArg(&Sv{})
	_ = (&Sv{}).recvAny()
	_ = constAny()
	_ = nilAny()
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "iifeptrarg", "main.cs"))

	arms := []struct {
		function string
		want     string // the literal's argument list, closing the call
		never    string // the value alias in its place
	}{
		{"shadow", "})(Ꮡs)", "})(s)"},
		{"other", "})(Ꮡs)", "})(s)"},
		{"plain", "})(Ꮡs);", "})(s);"},
		{"recv", "})(Ꮡr);", "})(r);"},
		{"named", "f(Ꮡs)", "f(s)"},
		{"local", "})(s);", "})(Ꮡs);"},
		{"anyArg", "})(Ꮡp.OrTypedNil());", "})(p);"},
		{"strArg", "})(new SvжStringer(Ꮡp));", "})(p);"},
		{"recvAny", "})(Ꮡr.OrTypedNil());", "})(r);"},
		{"constAny", "})((nint)5);", "})(5);"},
		{"nilAny", "})(p.OrTypedNil());", "})(p);"},
	}

	for _, arm := range arms {
		body := emittedFunctionBody(t, mainCs, arm.function)

		if !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in\n%s", arm.function, arm.want, body)
		}

		if strings.Contains(body, arm.never) {
			t.Errorf("%s: %q in\n%s", arm.function, arm.never, body)
		}
	}
}
