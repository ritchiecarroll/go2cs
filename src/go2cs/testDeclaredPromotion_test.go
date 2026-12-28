// testDeclaredPromotion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the calls of a promoted method that a _test.go file declares (testDeclaredPromotion.go; go-redis v8's
// export_test.go): the struct that promotes it is in the package's own assembly, which has no such member, so the converted
// test names the embedded fields. Without the pass each such line was CS1929 or CS1061.

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeTestDeclaredPromotionModule writes the package, the test file that adds the methods, and the two suites that call
// them: the same body inside the package and outside it. All pass under go test.
func writeTestDeclaredPromotionModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "tdp")

	external := `package tdp_test

import (
	"testing"

	Q "example.test/tdp"
)

func TestShapes(t *testing.T) {
	c := Q.New(3)
	eq(t, "pool", c.Pool().Len(), 3)
	eq(t, "shut", c.Shut(), -4)
	eq(t, "production", c.Close(), -3)
	d := Q.NewDeep(4)
	eq(t, "deep", d.Pool().Len(), 4)
	eq(t, "deep pointer", (&d).Shut(), -5)
	eq(t, "call", Q.NewDeep(5).Pool().Len(), 5)
	e := Q.NewDeeper(6)
	eq(t, "deeper", e.Add(1), 7)
	eq(t, "deeper value", e.Get(), 7)
	func() {
		defer e.Reset()
		eq(t, "before the deferred call", e.Get(), 7)
	}()
	eq(t, "after the deferred call", e.Get(), 0)
	o := Q.NewOther(2)
	o.Add(5)
	v := *o
	v.Add(1)
	eq(t, "a copy", v.Get(), 8)
	eq(t, "the original", o.Get(), 7)
	f, g := o.Add, o.Get
	eq(t, "method value", f(1), 8)
	eq(t, "value method value", g(), 7)
	list := []*Q.Other{o, Q.NewOther(1)}
	for _, x := range list {
		x.Add(10)
	}
	eq(t, "element", list[0].Get()+list[1].Get(), 29)
	byName := map[string]*Q.Other{"o": o}
	eq(t, "map element", byName["o"].Add(1), 19)
	b := Q.NewBoxed("a")
	b.Set("b")
	eq(t, "generic", len(b.Value()), 1)
	h := Q.NewGen(41)
	h.Set(h.Value() + 1)
	eq(t, "generic outer", h.Value(), 42)
	var x Q.HasExported
	x.Inc()
	eq(t, "exported", x.Inc(), 2)
	var own Q.OwnOuter
	own.Bump()
	eq(t, "own", own.Bump(), 2)
	w := wrap{c, 1}
	eq(t, "embedded in the test", w.Pool().Len(), 3)
	done := make(chan int)
	go func() { done <- o.Get() }()
	eq(t, "goroutine", <-done, 19)
	var none *Q.Other
	eq(t, "nil", caught(func() { none.Add(1) }), 1)
}

type wrap struct {
	*Q.Client
	k int
}

func caught(f func()) (n int) {
	defer func() {
		if recover() != nil {
			n = 1
		}
	}()
	f()
	return 0
}

func eq(t *testing.T, name string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: %d, want %d", name, got, want)
	}
}
`

	inside := strings.NewReplacer("package tdp_test", "package tdp", "\n\tQ \"example.test/tdp\"\n", "", "Q.", "", "TestShapes", "TestInside").Replace(external)

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/tdp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "tdp.go"), `package tdp

type pool struct{ n int }

func (p *pool) Len() int { return p.n }

type baseClient struct{ p *pool }

func (c *baseClient) Close() int { return -c.p.n }

type byValue struct{ m int }

type Client struct {
	*baseClient
	Name string
}

type Other struct {
	byValue
	Name string
}

type Deep struct {
	k int
	*Client
}

type middle struct {
	pad int
	byValue
}

type Deeper struct {
	k int
	middle
}

type box[T any] struct{ v T }

type Boxed struct {
	pad int
	box[string]
}

type GenOuter[T any] struct {
	pad int
	box[T]
}

type Exported struct{ n int }

type HasExported struct{ Exported }

func New(n int) *Client              { return &Client{&baseClient{&pool{n}}, "c"} }
func NewOther(n int) *Other          { return &Other{byValue{n}, "o"} }
func NewDeep(n int) Deep             { return Deep{1, New(n)} }
func NewDeeper(n int) *Deeper        { return &Deeper{1, middle{2, byValue{n}}} }
func NewBoxed(s string) *Boxed       { return &Boxed{1, box[string]{s}} }
func NewGen[T any](v T) *GenOuter[T] { return &GenOuter[T]{1, box[T]{v}} }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "export_test.go"), `package tdp

func (c *baseClient) Pool() *pool { return c.p }

func (b *byValue) Add(k int) int { b.m += k; return b.m }

func (b byValue) Get() int { return b.m }

func (b *byValue) Reset() { b.m = 0 }

func (b *box[T]) Set(v T) { b.v = v }

func (b box[T]) Value() T { return b.v }

func (e *Exported) Inc() int { e.n++; return e.n }

// Close is of the production file; Shut of this one calls it.
func (c *baseClient) Shut() int { return c.Close() - 1 }

type ownTest struct{ n int }

func (o *ownTest) Bump() int { o.n++; return o.n }

type OwnOuter struct{ ownTest }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "x_test.go"), external)
	writeModuleFile(t, filepath.Join(moduleDir, "in_test.go"), inside)

	return moduleDir
}

func TestATestDeclaredPromotedMethodIsCalledThroughItsEmbeds(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	outRoot := filepath.Join(root, "out")

	output, err := runTestsRecurse(t, writeTestDeclaredPromotionModule(t, root), outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	for _, name := range []string{"x_test.cs", "in_test.cs"} {
		emitted := readGenerated(t, filepath.Join(outRoot, "src", "example.test", "tdp", name))

		for _, want := range []string{
			"c.baseClient.Pool().Len()",
			"d.Client.baseClient.Pool().Len()",
			"e.Ꮡmiddle.ᏑbyValue.Add(1)",
			"e.middle.byValue.Get()",
			"var f = o.ᏑbyValue.Add;",
			// The call among the arguments runs first (issue 76), each through the embedded field.
			" = h.box.Value();",
			"h.Ꮡbox.Set(evalᴛ1 + 1)",
			// Control: a method of a production file keeps the promoted form.
			"c.Close()",
		} {
			if !strings.Contains(emitted, want) {
				t.Errorf("%s: missing %s in:\n%s", name, want, emitted)
			}
		}
	}
}

// TestATestDeclaredPromotedMethodBuildsAndRuns is the same module built and run against go test.
func TestATestDeclaredPromotedMethodBuildsAndRuns(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()

	output, err := runTestsRecurseAction(t, "all", writeTestDeclaredPromotionModule(t, root), filepath.Join(root, "out"))

	if err != nil || !strings.Contains(output, "-tests example.test/tdp: validated") {
		t.Errorf("go2cs -tests -recurse -test-action all: %v\n%s", err, output)
	}
}
