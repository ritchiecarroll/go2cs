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

// unitFunction answers a non-generic function's emission, one-line bodies included: its declaration line through the
// line before the next declaration.
func unitFunction(t *testing.T, mainCs, name string) string {
	t.Helper()

	lines := strings.Split(mainCs, "\n")

	for i, line := range lines {
		if !strings.Contains(line, " "+name+"(") || !strings.Contains(line, "static ") {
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
