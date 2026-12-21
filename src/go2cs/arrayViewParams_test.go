// arrayViewParams_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the PARAMETER a view reaches (docs/phase4/DESIGN-array-pointer-doors.md, section 24, arrayViewParams.go):
// a `*[N]E` parameter that a view `(*[N]E)(unsafe.Pointer(…))` may reach is kept boxed at the call and read through
// its box in the body. Before it, the parameter dereferenced the pointer once, which a view has no array<E> to
// answer: a ref-lowered call `f(ref (a).DerefOrNull())` or a boxed entry alias `ref var a = ref Ꮡa.DerefOrNull();`,
// and x/crypto/sha3's keccakF1600 panicked on its first call. The control carries the scope: a function only an
// ordinary array reaches keeps its ref-lowered signature and its call.

package main

import (
	"strings"
	"testing"
)

func TestArrayViewParameterReadsThroughItsBox(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertFieldViewModule(t, "arrayviewparam", `package main

import (
	"fmt"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

func twice(a *[25]uint64) {
	mix(a)
	mix(a)
}

func sum(a *[25]uint64) uint64 {
	var s uint64
	for _, x := range a {
		s += x
	}
	return s
}

func copied(a *[25]uint64) uint64 {
	var s uint64
	for _, x := range *a {
		s += x
	}
	return s
}

func reset(a *[25]uint64, v [25]uint64) {
	*a = v
}

func window(a *[25]uint64) []uint64 {
	return a[2:5]
}

func tail(a *[25]uint64) uint64 {
	return a[24]
}

func control(a *[4]uint64) {
	a[0]++
}

func deferred(a *[25]uint64) {
	a[0] += 100
}

func spawned(a *[25]uint64, done chan bool) {
	a[1] += 1
	done <- true
}

func sites(p *[25]uint64) {
	done := make(chan bool)
	go spawned(p, done)
	<-done
	defer deferred(p)
}

// deferredConv is reached only by the conversion written in siteConv's defer call.
func deferredConv(a *[25]uint64) {
	a[0] += 200
}

func siteConv(d *state) {
	defer deferredConv((*[25]uint64)(unsafe.Pointer(&d.a)))
}

var shared *[25]uint64

func global(a *[25]uint64) uint64 {
	return a[2]
}

func deref(a *[25]uint64) uint64 {
	return (*a)[5]
}

func first[T any](a *[25]uint64, t T) uint64 {
	return a[6]
}

func pair[T, U any](a *[25]uint64, t T, u U) uint64 {
	return a[7]
}

func (d *state) two(a *[25]uint64) uint64 {
	return a[8]
}

type box[T any] struct{ t T }

func (b *box[T]) third(a *[25]uint64) uint64 {
	return a[9]
}

func (d *state) permute() {
	var a *[25]uint64
	if uintptr(unsafe.Pointer(&d.a))%8 != 0 {
		a = new([25]uint64)
	} else {
		a = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	twice(a)
}

func (d *state) snapshot(a *[25]uint64) [25]uint64 {
	return *a
}

func main() {
	d := new(state)
	d.permute()
	p := (*[25]uint64)(unsafe.Pointer(&d.a))
	reset(p, [25]uint64{})
	fmt.Println(sum(p), copied(p), window(p), d.snapshot(p)[0])
	c := p
	fmt.Println(tail(c))
	sites(p)
	siteConv(d)
	shared = p
	var c3 = c
	fmt.Println(global(shared), deref(c3), first[int](p, 1), pair[int, string](p, 1, "s"), (*state).two(d, p), (&box[int]{}).third(p))
	var m [4]uint64
	control(&m)
	fmt.Println(m[0])
}
`)

	for _, arm := range []struct {
		function string
		expected []string
	}{
		{"mix", []string{"mix(/*[25]*/ ж<array<uint64>> a)", "a.ElementRef(i) = a.ElementRef(i) * 31"}},
		{"twice", []string{"twice(/*[25]*/ ж<array<uint64>> a)", "mix(a);"}},
		{"sum", []string{"in @unsafe.ArrayPointer<uint64>.Elements(a, 25))"}},
		{"copied", []string{"in range(@unsafe.ArrayPointer<uint64>.Load(a)))"}},
		{"reset", []string{"@unsafe.ArrayPointer<uint64>.Store(a, v);"}},
		{"window", []string{"return a.slice(2, 5);"}},
		{"permute", []string{"twice(a);"}},
		{"snapshot", []string{"return @unsafe.ArrayPointer<uint64>.Load(a);"}},
		{"tail", []string{"tail(/*[25]*/ ж<array<uint64>> a)", "return a.ElementRef(24);"}},
		// A defer site, a go site and a package variable: each passes a view, so each callee keeps its box
		// (P3 seat read 88, MUST-FIX 1: these sites returned before the veto, CS0103 at the tip).
		{"deferred", []string{"deferred(/*[25]*/ ж<array<uint64>> a)", "a.ElementRef(0) += 100;"}},
		{"spawned", []string{"spawned(/*[25]*/ ж<array<uint64>> a,", "a.ElementRef(1) += 1;"}},
		{"global", []string{"global(/*[25]*/ ж<array<uint64>> a)", "return a.ElementRef(2);"}},
		// The conversion written in the defer call, with no carrier reaching the callee (P3 close-check, SHOULD-FIX 1).
		{"deferredConv", []string{"deferredConv(/*[25]*/ ж<array<uint64>> a)", "a.ElementRef(0) += 200;"}},
		// The dereference indexed, a var carrier, explicit type arguments, a method expression and a method of
		// a generic type (SHOULD-FIX 3 and the NOTE shapes).
		{"deref", []string{"return a.ElementRef(5);"}},
		{"first<T>", []string{"return a.ElementRef(6);"}},
		{"pair<T, U>", []string{"return a.ElementRef(7);"}},
		{"two", []string{"return a.ElementRef(8);"}},
		{"third<T>", []string{"return a.ElementRef(9);"}},
	} {
		body := emittedFunctionBody(t, mainCs, arm.function)

		for _, expected := range arm.expected {
			if !strings.Contains(body, expected) {
				t.Errorf("%s: expected %q, got:\n%s", arm.function, expected, body)
			}
		}

		// Neither form that dereferences the pointer once may be emitted: a view has no array<E> behind it.
		if strings.Contains(body, "DerefOrNull()") && arm.function != "permute" || strings.Contains(body, "ref (a)") {
			t.Errorf("%s: a parameter a view may reach must not be dereferenced whole, got:\n%s", arm.function, body)
		}
	}

	// The control: only an ordinary array reaches control, so it keeps the ref-lowered signature and call.
	if body := emittedFunctionBody(t, mainCs, "control"); !strings.Contains(body, "control(ref array<uint64> a)") || !strings.Contains(body, "a[0]++;") {
		t.Errorf("control: expected the ref-lowered form, got:\n%s", body)
	}

	if body := emittedFunctionBody(t, mainCs, "main"); !strings.Contains(body, "control(ref m);") {
		t.Errorf("main: expected the ref-lowered call of control, got:\n%s", body)
	}
}
