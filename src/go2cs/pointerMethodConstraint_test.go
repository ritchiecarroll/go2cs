// pointerMethodConstraint_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"sort"
	"strings"
	"testing"
)

// The pointer-method constraint idiom, `[T any, PT interface{ *T; M() }]`: PT erases to its box and its methods ride a
// shape witness (pointerMethodCore, shapeWitness.go). The behavioral guard is PointerMethodConstraint; these rows pin
// the predicate, the selection of both spellings, and the three shapes the witness still refuses by name.

const pointerMethodFixture = `package pm

type Ref struct{ N int }

func (r *Ref) Set(s string) { r.N = len(s) }

type Setter[T any] interface {
	*T
	Set(string)
}

func Named[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

func Inline[T any, PT interface {
	*T
	Set(string)
}](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

func MethodValue[T any, PT Setter[T]](s string) T {
	var v T
	f := PT(&v).Set // REFUSED method-value
	f(s)
	return v
}

func ToInterface[T any, PT Setter[T]](s string) T {
	var v T
	var i interface{ Set(string) } = PT(&v) // REFUSED to-interface
	i.Set(s)
	return v
}

type Pair[K any] struct{ A K }

func (p *Pair[K]) Set(string) {}

func Use() {
	_ = Named[Ref]("a") // ALLOWED
	_ = Inline[Ref]("b")
	_ = MethodValue[Ref]("c")
	_ = ToInterface[Ref]("d")
	_ = Named[Pair[int]]("e") // REFUSED generic-pointer
}
`

// TestPointerMethodCoreRecognizesTheIdiom: the predicate takes the single non-tilde term *T beside methods, inline or
// named or through an embedded core, and nothing else: a methodless [P *T] stays the plain erasure (interfacePointerTerm),
// and a tilde, a second term or a term that is not a sibling type parameter's pointer declines.
func TestPointerMethodCoreRecognizesTheIdiom(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "pmc", `package pmc

type M interface{ M() }

type Core[T any] interface {
	*T
	M()
}

type Embedded[T any] interface {
	Core[T]
	N()
}

func named[T any, PT Core[T]]()                     {}
func inline[T any, PT interface{ *T; M() }]()        {}
func embedded[T any, PT Embedded[T]]()              {}
func methodless[T any, P *T]()                      {}
func tilde[T any, PT interface{ ~*T; M() }]()        {}
func twoTerms[T, U any, PT interface{ *T | *U; M() }]() {}
func concrete[PT interface{ *int; M() }]()          {}
func methodsOnly[T any, PT M]()                     {}
`)

	want := map[string]bool{"named": true, "inline": true, "embedded": true, "methodless": false, "tilde": false, "twoTerms": false, "concrete": false, "methodsOnly": false}
	scope := pkg.Types.Scope()

	for name, expected := range want {
		fn := scope.Lookup(name).(*types.Func)
		tps := fn.Type().(*types.Signature).TypeParams()
		last := tps.At(tps.Len() - 1)

		if _, got := pointerMethodCore(last); got != expected {
			t.Errorf("%s: pointerMethodCore = %v, want %v", name, got, expected)
		}
	}
}

// TestPointerMethodIdiomIsSelectedAndRefusedOnlyWhereStageOneStops: both spellings are selected for a witness, and the
// three shapes the witness does not carry yet are refused (GO2CS2013) on their own lines and nowhere else: a method
// value through PT, PT converted to a non-empty interface, and a pointer to a generic type.
func TestPointerMethodIdiomIsSelectedAndRefusedOnlyWhereStageOneStops(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "pm", pointerMethodFixture)
	refusal := prepareShapeWitness(pkg)

	var selected []string

	for object := range shapeWitnessDecls {
		selected = append(selected, object.Name())
	}

	sort.Strings(selected)

	if fmt.Sprint(selected) != fmt.Sprint([]string{"Inline", "MethodValue", "Named", "ToInterface"}) {
		t.Errorf("selected %v, want both spellings and the two refused bodies", selected)
	}

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds three stage-1 limits")
	}

	reasons := map[string]string{
		"REFUSED method-value":    "needs a witness delegate",
		"REFUSED to-interface":    "converts to the interface",
		"REFUSED generic-pointer": "is not to a non-generic named type of this package",
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range reasons {
		line := shapeWitnessFixtureLine(t, pointerMethodFixture, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
	}
}
