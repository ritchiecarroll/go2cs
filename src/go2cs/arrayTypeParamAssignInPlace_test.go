// arrayTypeParamAssignInPlace_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the in-place copy of an assignment to a type parameter's array. In Go an array IS its storage: `a[1] = z`
// copies z's elements INTO a's row, so a pointer, a slice or an element address taken from that row beforehand still
// names it. A concrete array takes golib's in-place `a[1].Assign(z)` (valueAssignInPlace); a type parameter whose core
// type is an array took the swap `a[1] = z.ΔCopy();`, which REPLACED the row's storage and left everything taken from it
// on the old one -- a silent stale pointer. It now takes golib's in-place copy for a location known only as a type
// argument, `GoValueAssign.CopyInto(ref a[1], z)`, for a row, a whole array, a literal, a swap and a compound use alike,
// and at every site that emits an in-place copy: a parenthesised or call-dereferenced target, a redeclaring `:=`, a range
// variable, a named result (one, and one of several) and a select receive. A generic struct holding the type parameter's
// array, assigned whole inside a generic body, takes its generated AssignFrom as the concrete struct does. The address of
// an element of a type parameter's array reached through a struct field or a slice element is aliased through that
// field's or element's box, as a local's is, not taken over a copy of the element.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// convertTypeParamArrayProbe converts a one-file module and returns its main.cs.
func convertTypeParamArrayProbe(t *testing.T, module, source string) string {
	t.Helper()
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+module+"\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", module, "main.cs"))
}

func TestAnAssignmentToATypeParameterArrayCopiesInPlace(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "tparrassign", `package main

type outer struct{ v int }

func faRow[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func faLit[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1] = B{}
	*p = v
	return a[1][2]
}

func faSwap[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1], a[0] = a[0], a[1]
	*p = v
	return a[1][2]
}

func faSlice[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	s := a[1][:]
	a[1] = z
	s[2] = v
	return a[1][2]
}

func faAdd[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	z[2] = 700
	p := &a[1][2]
	a[1] = z
	*p += v
	return a[1][2]
}

func faWhole[A ~[2]outer](v int) int {
	var a, z A
	p := &a[1].v
	a = z
	*p = v
	return a[1].v
}

func faConcrete(v int) int {
	var a [2][3]int
	var z [3]int
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

type holder[B ~[3]int] struct {
	n   int
	row B
}

func pair[B any](z B) (B, int) { return z, 3 }

func faParen[A ~[2]B, B ~[3]int](z B) A {
	var a A
	(a[1]) = z
	return a
}

func faRedeclare[B ~[3]int](z B) (B, int) {
	var row B
	row, n := z, 1
	return row, n
}

func faRange[A ~[2]B, B ~[3]int](a A) B {
	var row B
	var i int
	for i, row = range a {
		_ = i
	}
	return row
}

func faNamedOne[B ~[3]int](z B) (r B) {
	defer func() { r[0] = 1 }()
	return z
}

func faNamedTwo[B ~[3]int](z B) (r B, n int) {
	defer func() { r[0] = 1 }()
	return z, 2
}

func faSelect[B ~[3]int](ch chan B) B {
	var row B
	select {
	case row = <-ch:
	}
	return row
}

func faHolder[B ~[3]int](h, k holder[B], v int) int {
	s := h.row[:]
	h = k
	s[2] = v
	return h.row[2]
}

func faHolderSwap[B ~[3]int](h, k holder[B]) (holder[B], holder[B]) {
	h, k = k, h
	return h, k
}

type box[T any] struct{ v T }

func faBoxSwap[T any](a, b box[T]) (box[T], box[T]) {
	a, b = b, a
	return a, b
}

func faHolderInst(v int) int {
	h, k := holder[[3]int]{n: 1}, holder[[3]int]{n: 5}
	s := h.row[:]
	h = k
	s[2] = v
	return h.row[2]
}

func main() {
	_, _, _ = faRow[[2][3]int](4), faLit[[2][3]int](5), faSwap[[2][3]int](6)
	_, _, _ = faSlice[[2][3]int](7), faAdd[[2][3]int](407), faWhole[[2]outer](4)
	_ = faConcrete(4)
	z := [3]int{1, 2, 3}
	_ = faParen[[2][3]int](z)
	_, _ = faRedeclare(z)
	_ = faRange([2][3]int{z, z})
	_ = faNamedOne(z)
	_, _ = faNamedTwo(z)
	ch := make(chan [3]int, 1)
	ch <- z
	_ = faSelect(ch)
	_ = faHolder(holder[[3]int]{n: 1}, holder[[3]int]{n: 5}, 6)
	_ = faHolderInst(6)
	_, _ = faHolderSwap(holder[[3]int]{n: 1}, holder[[3]int]{n: 5})
	_, _ = faBoxSwap(box[[2]int]{}, box[[2]int]{})
	_ = pair(z)
}
`)
	const copyInto = "global::go.golib.GoValueAssign.CopyInto("

	arms := []struct {
		function string
		want     []string
		refuse   []string
	}{
		{"faRow", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faLit", []string{copyInto + "ref a[1], builtin.ArrayToType<B, nint>(new nint[]{}.array(3)));"}, []string{"a[1] = new B{}"}},
		// The swap takes each location by ref first and copies each operand, as a concrete array's swap does: an
		// operand read as it stands would share the row the first copy overwrites.
		{"faSwap", []string{"ref var aᴛ1 = ref a[1];", "ref var aᴛ3 = ref a[0];", "(var aᴛ2, var aᴛ4) = (a[0].ΔCopy(), a[1].ΔCopy());",
			copyInto + "ref aᴛ1, aᴛ2);", copyInto + "ref aᴛ3, aᴛ4);"}, []string{"(a[1], a[0]) = (a[0], a[1]);"}},
		{"faSlice", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faAdd", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z"}},
		{"faWhole", []string{copyInto + "ref a, z);"}, []string{"a = z"}},
		// A concrete array keeps its own in-place Assign.
		{"faConcrete", []string{"a[1].Assign(z);"}, []string{"CopyInto"}},
		// Every other site that emits an in-place copy: a parenthesised target (the mixed branch's no-identifier arm), a
		// redeclaring `:=` (its reassigned-identifier arm), a range variable, a named result alone and beside another, and a
		// select receive. Each opens the static call, never `target.CopyInto(`.
		{"faParen", []string{copyInto + "ref a[1], z);"}, []string{"a[1] = z", "(a[1])", ".global::"}},
		{"faRedeclare", []string{copyInto + "ref row, z);"}, []string{"row = z", ".global::"}},
		{"faRange", []string{copyInto + "ref row, vᴛ1);"}, []string{"row = vᴛ1", ".global::"}},
		{"faNamedOne", []string{copyInto + "ref r, z);"}, []string{"r = z", ".global::"}},
		{"faNamedTwo", []string{copyInto + "ref r, rᴛ1);"}, []string{"r = rᴛ1", ".global::"}},
		{"faSelect", []string{copyInto + "ref row, rowᴛ1);"}, []string{"row = rowᴛ1", ".global::"}},
		// A generic struct holding the type parameter's array, assigned whole in a generic body, takes its generated
		// AssignFrom (which copies the array field in place) as an instantiated one already does.
		{"faHolder", []string{"h.AssignFrom(k);"}, []string{"h = k"}},
		{"faHolderInst", []string{"h.AssignFrom(k);"}, []string{"h = k"}},
		// A swap of such structs copies its operands, as faSwap's does: the first in-place copy would otherwise overwrite
		// the storage the second one reads.
		{"faHolderSwap", []string{"= (k.ΔClone(), h.ΔClone());"}, []string{"= (k, h);"}},
		// A field of an unconstrained type parameter may hold an array too, and such a struct is replaced, not written in
		// place (holdsTypeParamArray): the swap moves each value with its storage.
		{"faBoxSwap", []string{"(a, b) = (b, a);"}, []string{"AssignFrom", "ΔClone(), "}},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		for _, want := range arm.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", arm.function, want, body)
			}
		}

		for _, refuse := range arm.refuse {
			if strings.Contains(body, refuse) {
				t.Errorf("%s: want no %q in\n%s", arm.function, refuse, body)
			}
		}
	}
}

func TestAnAddressOfATypeParameterArrayElementAliasesItsStorage(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "tparraddr", `package main

type holder[B ~[3]int] struct {
	n   int
	row B
}

type nest[B ~[3]int] struct{ h holder[B] }

func adField[B ~[3]int](h holder[B], v int) int {
	q := &h.row[2]
	*q = v
	return h.row[2]
}

func adFieldPtr[B ~[3]int](h *holder[B], v int) {
	q := &h.row[2]
	*q = v
}

func adNested[B ~[3]int](x nest[B], v int) int {
	q := &x.h.row[2]
	*q = v
	return x.h.row[2]
}

func adSliceElem[B ~[3]int](ss []B, v int) int {
	q := &ss[1][2]
	*q = v
	return ss[1][2]
}

type elem struct{ v int }

func (e *elem) set(v int) { e.v = v }

type owner[A ~[2]elem] struct{ arr A }

func (o *owner[A]) adRecvLeaf(i, v int) {
	q := &o.arr[i].v
	*q = v
}

func (o *owner[A]) adRecvValue(i int) func(int) { return o.arr[i].set }

func adLocal[A ~[2]B, B ~[3]int](a A, v int) int {
	q := &a[1][2]
	*q = v
	return a[1][2]
}

func main() {
	_ = adField(holder[[3]int]{}, 9)
	adFieldPtr(&holder[[3]int]{}, 8)
	_ = adNested(nest[[3]int]{}, 7)
	_ = adSliceElem([][3]int{{}, {}}, 6)
	_ = adLocal([2][3]int{}, 5)
	o := &owner[[2]elem]{}
	o.adRecvLeaf(0, 4)
	o.adRecvValue(1)(3)
}
`)

	arms := []struct {
		function string
		want     []string
		refuse   []string
	}{
		// A struct field holding the type parameter's array: the element is aliased through the field's box, the
		// generated accessor `Ꮡh.Ꮡrow` (`Ꮡh.of(holder<B>.Ꮡrow)`), as the field of a concrete array is, never boxed
		// over a copy of the element.
		{"adField", []string{"var q = Ꮡh.Ꮡrow.at<nint>(2);"}, []string{"Ꮡ(h.row[2])"}},
		{"adFieldPtr", []string{"var q = h.Ꮡrow.at<nint>(2);"}, []string{"Ꮡ(h.row[2])"}},
		{"adNested", []string{"var q = Ꮡx.Ꮡh.Ꮡrow.at<nint>(2);"}, []string{"Ꮡ(x.h.row[2])"}},
		// A slice element: through the element's box, as a concrete one is (`Ꮡ(ss, 1).at<nint>(2)`).
		{"adSliceElem", []string{"Ꮡ(ss, 1).at<nint>(2);"}, []string{"Ꮡ(ss[1][2])"}},
		// Under a pointer receiver the field's box is the receiver's, so the method takes the box as its receiver. A
		// `this ref` receiver has none, and the address named a box nothing declared (CS0103).
		{"adRecvLeaf", []string{"this ж<owner<A>> Ꮡo", "Ꮡo.Ꮡarr.at<elem>(i)"}, []string{"this ref owner<A> o"}},
		{"adRecvValue", []string{"this ж<owner<A>> Ꮡo", "Ꮡo.Ꮡarr.at<elem>(i).set"}, []string{"this ref owner<A> o"}},
		// A local's element already took its box; its spelling does not move.
		{"adLocal", []string{"Ꮡa.at<B>(1).at<nint>(2);"}, nil},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		for _, want := range arm.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", arm.function, want, body)
			}
		}

		for _, refuse := range arm.refuse {
			if strings.Contains(body, refuse) {
				t.Errorf("%s: want no %q in\n%s", arm.function, refuse, body)
			}
		}
	}
}
