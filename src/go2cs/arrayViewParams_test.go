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
