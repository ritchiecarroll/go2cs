// twinMapElemStore_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestTwinMapElemStoreEmission pins twinMapElemStore.go at the emission: a write to an element of a twin map field
// selected off a struct value binds to the field's ref door, a base C# cannot take by reference is boxed first, and
// a read, a pointer's field, a promoted twin and a defined type's forward keep their emission (they compile already).
// The behavioral row TwinMapElemStore runs every shape against go run.
func TestTwinMapElemStoreEmission(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/twinmapstore\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

// B.M closes A -> B -> map[string]A through its value, B.N through its key: both are twins.
type A struct{ B B }

type B struct {
	M map[string]A
	N map[chan A]int
}

type E struct{ B }

type DB B

var k = make(chan A)

func newB() B { return B{M: map[string]A{}, N: map[chan A]int{k: 1}} }

func (r *B) recv() { r.M["recv"] = A{} }

func viaParam(p *B) { p.M["param"] = A{} }

func repointed(p *B) {
	q := p
	f := func() { p = q }
	p.M["repointed"] = A{}
	f()
}

func captured(p *B) {
	f := func() { p.M["captured"] = A{} }
	f()
}

func result(src *B) (p *B) {
	p = src
	p.M["result"] = A{}
	return
}

func addressed(p *B) {
	pp := &p
	p.M["addressed"] = A{}
	_ = pp
}

func main() {
	b := newB()
	b.M["store"] = A{}
	b.N[k] += 2
	b.N[k]++

	for _, r := range []B{b} {
		r.M["ranged"] = A{}
	}

	newB().M["called"] = A{}

	p := &b
	p.M["pointer"] = A{}

	var e E
	e.B = newB()
	e.M["promoted"] = A{}

	d := DB(newB())
	d.M["defined"] = A{}
	pd := &d
	pd.M["indirect"] = A{}

	b.recv()
	viaParam(&b)
	repointed(&b)
	captured(&b)
	result(&b)
	addressed(&b)
	func(q *B) { q.M["lit"] = A{} }(&b)

	fmt.Println(len(b.M), b.N[k], len(b.M["read"].B.M))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "twinmapstore", "main.cs"))

	for _, want := range []string{
		// A variable base takes the door, for a store and for each compound form.
		`B.ᏑM(ref b)["store"] = `,
		`B.ᏑN(ref b)[k] += 2;`,
		`B.ᏑN(ref b)[k]++;`,
		// A range variable and a call's result are boxed first.
		`B.ᏑM(ref heap(r`,
		`B.ᏑM(ref heap(newB(), out _))["called"] = `,
		// A pointer the converter renders as the value it points at takes the door: the receiver, a parameter's entry
		// alias, a parameter read through its box, and one captured by a closure.
		`B.ᏑM(ref r)["recv"] = `,
		`B.ᏑM(ref p)["param"] = `,
		`B.ᏑM(ref p.DerefOrNull())["repointed"] = `,
		`B.ᏑM(ref p.Value)["captured"] = `,
		// Must not fire: a pointer's field, a promoted twin, a defined type and a defined type through a pointer; and
		// the pointers that stay boxes: a named result, a parameter whose address is taken, a func literal's parameter.
		`p.M["pointer"] = `,
		`e.M["promoted"] = `,
		`d.M["defined"] = `,
		`pd.Value.M["indirect"] = `,
		`p.M["result"] = `,
		`p.M["addressed"] = `,
		`q.M["lit"] = `,
		// A read keeps the by-value property.
		`b.M["read"]`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}

	for _, unwanted := range []string{`b.M["store"] = `, `b.N[k] += 2;`, `ᏑM(ref b)["read"]`} {
		if strings.Contains(mainCs, unwanted) {
			t.Errorf("unexpected %q in:\n%s", unwanted, mainCs)
		}
	}
}
