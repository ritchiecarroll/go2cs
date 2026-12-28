// arrayElementBoxReceiver_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the address of a field reached through an ARRAY ELEMENT (convUnaryExpr's `&X.f`), which a pointer method's
// receiver, a method value and an address operand all take. One field past the element converted through the element's
// own address, `ah.at(arrs.Ꮡsh, 1).Ꮡmu`; from the second field on, `ah.arr[1].base.inner`, no arm admitted the base and
// the `Ꮡ(value)` fallback boxed a COPY of `ah.arr[1].base`: a box method's write was lost, a lock taken on it was not
// held, and a method that stored its receiver kept a pointer to the copy. The same copy was taken through an element of
// a type parameter's array -- `(*p)[1]` with `p *A`, a pointer type parameter `[P ~*[2]T]` either way it is spelled, and
// a local `var a A` -- and through a pointer received from a channel, `(<-ch).base.inner`. Each now converts through
// the element's or the pointer's own box. The forms that converted before keep their emission byte for byte.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestAFieldOfAnArrayElementIsAddressedThroughTheElement(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/arrelem\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "sync"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) { i.v += n }

var kept *inner

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

type base struct{ inner }

type outer struct{ base }

type deep outer

type shard struct{ mu sync.Mutex }

type wshard struct{ shard }

type arrs struct {
	wsh [2]wshard
	sh  [2]shard
	arr [2]outer
}

// Two fields and more past an element of an array field behind a pointer.
func elemLock(ah *arrs) { ah.wsh[1].shard.mu.Lock() }

func elemKeep(ah *arrs, v int) { ah.arr[1].base.inner.Keep(v) }

func elemPromotedKeep(ah *arrs, v int) { ah.arr[1].base.Keep(v) }

func elemMethodValue(ah *arrs) func(int) { return ah.arr[0].base.inner.Keep }

func elemAddress(ah *arrs) *inner { return &ah.arr[1].base.inner }

func elemExplicit(p *arrs, v int) { (*p).arr[1].base.inner.Keep(v) }

func (a *arrs) elemLockIn(i int) { a.wsh[i].shard.mu.Lock() }

// An element of a type parameter's array.
func coreArrayKeep[A ~[2]outer](p *A, v int) { (*p)[1].base.inner.Keep(v) }

func coreArrayElem[A ~[2]outer](p *A) *outer { return &(*p)[1] }

func corePointerKeep[P ~*[2]outer](p P, v int) { (*p)[0].base.inner.Keep(v) }

func corePointerTwin[P ~*[2]outer](p P) *inner { return &p[1].base.inner }

func coreLocalKeep[A ~[2]outer](v int) int {
	var a A
	a[1].base.inner.Keep(v)
	return a[1].v
}

func coreDeferSet[A ~[2]outer](p *A, v int) {
	defer (*p)[0].base.inner.Set(v)
}

// A pointer received from a channel, spelled with and without the dereference, through a struct and through a
// type defined over one, and an address taken through the dereference. A method that keeps its receiver takes it as
// the box; a method that only writes it binds the dereference in place.
func recvHead(ch chan *outer) { (<-ch).base.inner.Add(1) }

func recvStarHead(ch chan *outer) { (*<-ch).base.inner.Keep(1) }

func recvDefined(ch chan *deep) { (<-ch).base.inner.Keep(1) }

func recvStarDefined(ch chan *deep) { (*<-ch).base.inner.Keep(1) }

func recvStarAddress(ch chan *outer) *inner { return &(*<-ch).base.inner }

// Controls: one field past the element, the promoted spelling, a slice element and a local array.
func ctlOneField(ah *arrs) { ah.sh[1].mu.Lock() }

func ctlPromoted(ah *arrs) { ah.wsh[0].mu.Lock() }

func ctlSlice(s []outer, v int) { s[1].base.inner.Keep(v) }

func ctlLocal(v int) int {
	var la [2]outer
	la[1].base.inner.Keep(v)
	return la[1].v
}

func main() {
	ah := &arrs{}
	elemLock(ah)
	elemKeep(ah, 1)
	elemPromotedKeep(ah, 2)
	_ = elemMethodValue(ah)
	_ = elemAddress(ah)
	elemExplicit(ah, 3)
	ah.elemLockIn(0)
	var arr [2]outer
	coreArrayKeep(&arr, 4)
	_ = coreArrayElem(&arr)
	corePointerKeep(&arr, 5)
	_ = corePointerTwin(&arr)
	_ = coreLocalKeep[[2]outer](6)
	coreDeferSet(&arr, 7)
	ch := make(chan *outer, 1)
	ch <- &outer{}
	recvHead(ch)
	ch <- &outer{}
	recvStarHead(ch)
	ch <- &outer{}
	_ = recvStarAddress(ch)
	chd := make(chan *deep, 1)
	chd <- &deep{}
	recvDefined(chd)
	chd <- &deep{}
	recvStarDefined(chd)
	ctlOneField(ah)
	ctlPromoted(&arrs{})
	ctlSlice([]outer{{}, {}}, 8)
	_ = ctlLocal(9)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "arrelem", "main.cs"))

	arms := []struct {
		function string
		want     []string
	}{
		{"elemLock", []string{"ah.at(arrs.Ꮡwsh, 1).Ꮡshard.Ꮡmu.Lock();"}},
		{"elemKeep", []string{"ah.at(arrs.Ꮡarr, 1).Ꮡbase.Ꮡinner.Keep(v);"}},
		{"elemPromotedKeep", []string{"ah.at(arrs.Ꮡarr, 1).Ꮡbase.of(@base.Ꮡinner).Keep(v);"}},
		{"elemMethodValue", []string{"return ah.at(arrs.Ꮡarr, 0).Ꮡbase.Ꮡinner.Keep;"}},
		{"elemAddress", []string{"return ah.at(arrs.Ꮡarr, 1).Ꮡbase.Ꮡinner;"}},
		{"elemExplicit", []string{"p.at(arrs.Ꮡarr, 1).Ꮡbase.Ꮡinner.Keep(v);"}},
		{"elemLockIn", []string{"Ꮡ(a.wsh, i).Ꮡshard.Ꮡmu.Lock();"}},
		{"recvHead", []string{"(ᐸꟷ(ch)).Ꮡbase.Ꮡinner.Add(1);"}},
		{"recvStarHead", []string{"(ᐸꟷ(ch)).Ꮡbase.Ꮡinner.Keep(1);"}},
		{"recvDefined", []string{"(ᐸꟷ(ch)).of(deep.Ꮡbase).Ꮡinner.Keep(1);"}},
		{"recvStarDefined", []string{"(ᐸꟷ(ch)).of(deep.Ꮡbase).Ꮡinner.Keep(1);"}},
		{"recvStarAddress", []string{"return (ᐸꟷ(ch)).Ꮡbase.Ꮡinner;"}},
		{"ctlOneField", []string{"ah.at(arrs.Ꮡsh, 1).Ꮡmu.Lock();"}},
		{"ctlPromoted", []string{"ah.at(arrs.Ꮡwsh, 0).of(wshard.Ꮡmu).Lock();"}},
		{"ctlSlice", []string{"Ꮡ(s, 1).Ꮡbase.Ꮡinner.Keep(v);"}},
		{"ctlLocal", []string{"Ꮡla.at<outer>(1).Ꮡbase.Ꮡinner.Keep(v);"}},
	}

	for _, arm := range arms {
		body := unitFunction(t, mainCs, arm.function)

		for _, want := range arm.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s: want %q in\n%s", arm.function, want, body)
			}
		}
	}

	// A generic function's lines are read off the unit: its header carries constraints.
	for _, want := range []string{
		"p.at<outer>(1).Ꮡbase.Ꮡinner.Keep(v);",
		"return p.at<outer>(1);",
		"(p?.Box).at<outer>(0).Ꮡbase.Ꮡinner.Keep(v);",
		"return (p?.Box).at<outer>(1).Ꮡbase.Ꮡinner;",
		"ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);",
		"Ꮡa.at<outer>(1).Ꮡbase.Ꮡinner.Keep(v);",
		"defer(p.at<outer>(0).Ꮡbase.Ꮡinner.Set, v,",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("generic arm: want %q in the unit", want)
		}
	}

	// No arm boxes a copy of a value path: `Ꮡ(x.f)` or `Ꮡ((x)[i].f)` before a field step.
	for _, copyForm := range []string{"Ꮡ(ah.", "Ꮡ(p.", "Ꮡ((p", "Ꮡ(a[", "Ꮡ((ᐸꟷ", "Ꮡ((~(ᐸꟷ"} {
		if strings.Contains(mainCs, copyForm) {
			t.Errorf("a box over a copy, %q, in the unit", copyForm)
		}
	}
}

// An element of a type parameter's array, `A` with `[A ~[2]T]`, is addressed through the array's box `Ꮡa`
// (coreArrayElementBox). The declaration must create that box whenever the address is spelled through it: a type
// parameter is inherently heap-allocated to the escape analysis, whose box gate counted only a bare `&a`, so an
// element's address that was the array's FIRST use named a box nothing declared (CS0103), and a PARAMETER's element
// address boxed a copy (`Ꮡ(a[0])`), losing the write. Each arm below takes the address with no earlier use that boxes
// the array; the controls only read an element and stay unboxed.
func TestAnElementAddressOfATypeParameterArrayBoxesTheArray(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tparrbox\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type inner struct{ v int }

type base struct{ inner inner }

type outer struct {
	base  base
	inner inner
	v     int
}

func tpaFieldChain[A ~[2]outer](v int) int {
	var a A
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

func tpaElem[A ~[2]outer](v int) int {
	var a A
	e := &a[0]
	e.v = v
	return a[0].v
}

func tpaLeaf[A ~[2]outer](v int) int {
	var a A
	p := &a[0].base.inner.v
	*p = v
	return a[0].base.inner.v
}

func tpaRange[A ~[2]outer](v int) int {
	var a A
	for i := range 2 {
		q := &a[i].base.inner
		q.v = v + i
	}
	return a[0].base.inner.v + a[1].base.inner.v
}

func tpaNamed[A ~[2]outer](v int) (a A) {
	q := &a[0].base.inner
	q.v = v
	return
}

func tpaCopy[A ~[2]outer](v int) (int, int, bool) {
	var a A
	b := a
	kept := &b[1].inner
	kept.v = v
	return a[1].inner.v, b[1].inner.v, kept == &b[1].inner
}

func tpaParam[A ~[2]outer](a A, v int) int {
	q := &a[0].base.inner
	q.v = v
	return a[0].base.inner.v
}

func tpaReadOnly[A ~[2]outer]() int {
	var a A
	return a[1].base.inner.v
}

func tpaParamReadOnly[A ~[2]outer](a A) int { return a[0].v }

type arr [2]outer

func main() {
	_, _, _, _ = tpaFieldChain[arr](1), tpaElem[arr](2), tpaLeaf[arr](3), tpaRange[arr](4)
	_ = tpaNamed[arr](5)
	_, _, _ = tpaCopy[arr](6)
	_, _, _ = tpaParam(arr{}, 7), tpaReadOnly[arr](), tpaParamReadOnly(arr{})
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tparrbox", "main.cs"))

	const boxedLocal = "ref var a = ref heap(builtin.ArrayZero<A, outer>(2), out var Ꮡa);"

	arms := []struct {
		function string
		want     []string
		refuse   []string
	}{
		{"tpaFieldChain", []string{boxedLocal, "var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;"}, nil},
		{"tpaElem", []string{boxedLocal, "var e = Ꮡa.at<outer>(0);"}, nil},
		{"tpaLeaf", []string{boxedLocal, "var p = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner.Ꮡv;"}, nil},
		{"tpaRange", []string{boxedLocal, "var q = Ꮡa.at<outer>(i).Ꮡbase.Ꮡinner;"}, nil},
		{"tpaNamed", []string{boxedLocal, "var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;"}, nil},
		// The copy boxes its own storage; the original stays a plain local, so a write through the copy's element
		// cannot reach it.
		{"tpaCopy", []string{"A a = builtin.ArrayZero<A, outer>(2);", "ref var b = ref heap<A>(a.ΔCopy(), out var Ꮡb);",
			"var kept = Ꮡb.at<outer>(1).Ꮡinner;"}, nil},
		// A parameter is boxed at entry over its own copy, so the caller's array is untouched.
		{"tpaParam", []string{"ref var a = ref heap(aʗp.ΔCopy(), out var Ꮡa);", "var q = Ꮡa.at<outer>(0).Ꮡbase.Ꮡinner;"}, nil},
		{"tpaReadOnly", []string{"A a = builtin.ArrayZero<A, outer>(2);"}, []string{"heap("}},
		{"tpaParamReadOnly", []string{"(A a)"}, []string{"heap(", "aʗp"}},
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

	// No arm boxes a copy of an element: `Ꮡ(a[` or `Ꮡ(b[`.
	for _, copyForm := range []string{"Ꮡ(a[", "Ꮡ(b["} {
		if strings.Contains(mainCs, copyForm) {
			t.Errorf("a box over a copy, %q, in the unit", copyForm)
		}
	}
}

// The follow-ups to a type parameter's array (COORD's review of the element-address seat). A by-value parameter whose
// element is written in place -- a field of an element, `a[0].v = v`, an element of an element, `a[1][2] = v`, or a
// pointer method's receiver, `a[0].Add(v)` -- takes its entry copy, as an element assignment does, so the write stays in
// the callee's own array (genericElementPathWritten); a local copy written that way takes its own copy too. An element
// address through two type parameters is aliased through the outer element's box. A deferred pointer method on an
// element, inside a func literal, shares the array's box rather than a snapshot whose box is never declared. A pointer
// method called on an element with no `&` keeps the plain local.
func TestATypeParameterArrayElementWrittenInPlaceStaysTheCalleesOwn(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/tparrwrite\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type inner struct{ v int }

func (i *inner) Add(n int) { i.v += n }

type base struct{ inner inner }

type outer struct {
	base  base
	inner inner
	v     int
}

func (o *outer) Add(n int) { o.v += n }

func (o outer) Get() int { return o.v }

func fuSet[A ~[2]outer](a A, v int) { a[0].v = v }

func fuDeep[A ~[2]outer](a A, v int) int {
	a[1].base.inner.v += v
	return a[1].base.inner.v
}

func fuInc[A ~[2]outer](a A) int {
	a[0].v++
	return a[0].v
}

func fuMeth[A ~[2]outer](a A, v int) { a[0].Add(v) }

func fuRange[A ~[2]outer](a A, v int) {
	for i := range a {
		a[i].v = v
	}
}

func fuNested[A ~[2]B, B ~[3]int](a A, v int) { a[1][2] = v }

func fuLit[A ~[2]outer](ps A, v int) {
	f := func(a A) { a[0].v = v }
	f(ps)
}

func fuLocal[A ~[2]outer](a A, v int) int {
	b := a
	b[0].v = v
	return a[0].v
}

func fuRead[A ~[2]outer](a A) int { return a[0].v }

func fuFieldRead[A ~[2]outer](a A) int {
	x := a[1].base.inner.v
	return x
}

func fuValueMethod[A ~[2]outer](a A) int { return a[0].Get() }

func fuTwo[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	*p = v
	return a[1][2]
}

func fuDeferLocal[A ~[2]outer](v int) int {
	var a A
	func() { defer a[0].Add(v) }()
	return a[0].v
}

func fuDeferNamed[A ~[2]outer](v int) (a A) {
	func() { defer a[0].Add(v) }()
	return
}

func fuImplicit[A ~[2]outer](v int) int {
	var a A
	a[0].Add(v)
	return a[0].v
}

func fuImplicitRange[A ~[2]outer](v int) int {
	var a A
	for i := range a {
		a[i].Add(v)
	}
	return a[0].v
}

// A pointer method PROMOTED to the element through two embedded value structs: with no address-of it keeps the plain
// local, and only the box predicate keeps it from naming a box the declaration never made (A's H3 plant).
type pinner struct{ v int }

func (i *pinner) Add(n int) { i.v += n }

type pbase struct{ pinner }

type pouter struct{ pbase }

func fuPromotedLocal[A ~[2]pouter](v int) int {
	var a A
	a[0].Add(v)
	a[1].pbase.pinner.Add(v + 1)
	return a[0].v*100 + a[1].v
}

func fuPromotedRange[A ~[2]pouter](v int) int {
	var a A
	for i := range a {
		a[i].Add(v + i)
	}
	return a[0].v*100 + a[1].v
}

func fuPromotedClosure[A ~[2]pouter](v int) int {
	var a A
	f := func() { a[0].Add(v) }
	f()
	f()
	return a[0].v
}

type arr [2]outer

type arr2 [2][3]int

func main() {
	var ps arr
	fuSet(ps, 1)
	_, _ = fuDeep(ps, 2), fuInc(ps)
	fuMeth(ps, 3)
	fuRange(ps, 4)
	fuNested[arr2, [3]int](arr2{}, 5)
	fuLit(ps, 6)
	_, _, _, _ = fuLocal(ps, 7), fuRead(ps), fuFieldRead(ps), fuValueMethod(ps)
	_, _ = fuTwo[arr2, [3]int](8), fuDeferLocal[arr](9)
	_ = fuDeferNamed[arr](10)
	_, _ = fuImplicit[arr](11), fuImplicitRange[arr](12)
	_, _, _ = fuPromotedLocal[[2]pouter](1), fuPromotedRange[[2]pouter](5), fuPromotedClosure[[2]pouter](6)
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "tparrwrite", "main.cs"))
	const entryCopy = "a = a.ΔCopy();"

	arms := []struct {
		function string
		want     []string
		refuse   []string
	}{
		{"fuSet", []string{entryCopy, "a[0].v = v;"}, nil},
		{"fuDeep", []string{entryCopy, "a[1].@base.inner.v += v;"}, nil},
		{"fuInc", []string{entryCopy, "a[0].v++;"}, nil},
		{"fuMeth", []string{entryCopy, "a[0].Add(v);"}, nil},
		{"fuRange", []string{entryCopy, "a[i].v = v;"}, nil},
		{"fuNested", []string{entryCopy, "a[1][2] = v;"}, nil},
		{"fuLit", []string{entryCopy, "a[0].v = v;"}, nil},
		{"fuLocal", []string{entryCopy, "var b = a.ΔCopy();"}, nil},
		// Reads take no copy.
		{"fuRead", []string{"return a[0].v;"}, []string{"ΔCopy"}},
		{"fuFieldRead", []string{"x = a[1].@base.inner.v;"}, []string{"ΔCopy"}},
		{"fuValueMethod", []string{"return a[0].Get();"}, []string{"ΔCopy"}},
		{"fuTwo", []string{"var p = Ꮡa.at<B>(1).at<nint>(2);"}, []string{"Ꮡ(a["}},
		{"fuDeferLocal", []string{"defer(Ꮡa.at<outer>(0).Add, v, ref ᒐ);"}, []string{"aʗ1"}},
		{"fuDeferNamed", []string{"defer(Ꮡa.at<outer>(0).Add, v, ref ᒐ);"}, []string{"aʗ1"}},
		{"fuImplicit", []string{"a[0].Add(v);"}, []string{"Ꮡa"}},
		{"fuImplicitRange", []string{"a[i].Add(v);"}, []string{"Ꮡa"}},
		{"fuPromotedLocal", []string{"A a = GoArrayZero.Of<A, Aᴀ>();", "a[0].pbase.pinner.Add(v);"}, []string{"Ꮡa"}},
		{"fuPromotedRange", []string{"a[i].pbase.pinner.Add(v + i);"}, []string{"Ꮡa"}},
		// A func literal that calls the promoted method shares the array's box (item 3), never a snapshot.
		{"fuPromotedClosure", []string{"ref var a = ref heap(GoArrayZero.Of<A, Aᴀ>(), out var Ꮡa);",
			"Ꮡa.at<pouter>(0).of(pouter.Ꮡpinner).Add(v);"}, []string{"aʗ1"}},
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

// unitFunction answers a function's emission, one-line bodies included: its declaration line through the line before
// the next declaration. A generic function's header names it as `name<`.
func unitFunction(t *testing.T, mainCs, name string) string {
	t.Helper()

	lines := strings.Split(mainCs, "\n")

	for i, line := range lines {
		if !(strings.Contains(line, " "+name+"(") || strings.Contains(line, " "+name+"<")) || !strings.Contains(line, "static ") {
			continue
		}

		end := i + 1

		for end < len(lines) && !strings.Contains(lines[end], "static ") {
			end++
		}

		return strings.Join(lines[i:end], "\n")
	}

	t.Fatalf("no emitted function %q", name)

	return ""
}
