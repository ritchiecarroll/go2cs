// typeParamArrayElementAddress_test.go - Gbtc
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

// TestTypeParamArrayElementAddressAliases guards the address of an element through a type parameter whose type is a
// pointer to an array, with one core pointer type (`[P ~*[3]int]`) or erased (`[P *[3]int]`): `&p[i]` aliases the
// element through the box, `(p?.Box).at<E>(i)` or the box's own `.at<E>(i)`, as a plain `*[3]int` does, and so does
// the base of `&p[i].x`. Boxing a copy of the element (`Ꮡ(p.Value[1])`, `Ꮡ(p[1])`) lost every write through it.
// Behavioral TypeParamPointerCoreConv runs the shapes against Go.
func TestTypeParamArrayElementAddressAliases(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/elemaddr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type cell struct{ x int }

func tilde[P ~*[2]cell](p P, i int) int {
	q := &p[i]
	r := &p[1].x
	*r = 7
	return q.x
}

func exact[P *[2]cell](p P, i int) int {
	q := &p[i]
	r := &p[1].x
	*r = 7
	return q.x
}

func main() {
	a, b := [2]cell{}, [2]cell{}
	_ = tilde(&a, 0) + exact(&b, 1)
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "elemaddr", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"    var q = (p?.Box).at<cell>(i);\n",    // the core pointer's element address
		"    var r = (p?.Box).at<cell>(1).Ꮡx;\n", // and the base of a field address in it
		"    var q = p.at<cell>(i);\n",           // the erased parameter's
		"    var r = p.at<cell>(1).Ꮡx;\n",        // and its field address's base
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an element address through a pointer-to-array type parameter changed: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

// TestTypeParamPointerIndexedThroughItsBox guards two routes through a type parameter that stands for a pointer to an
// array. An element address two levels deep, `&p[1][2]` and `&p[1].in[1]`, chains its element addresses on the
// pointer's box, `p.at<array<nint>>(1).at<nint>(2)`, as a plain `*[2][3]int` does; it took the naive prefix
// (`Ꮡp.Value[1].at<nint>(2)`, CS0103; `p[1].at<nint>(2)`, CS0021). And an ERASED P reached other than by its own name
// (`ps[0][1]`, `(*pp)[2]`, a local copy) is its box, so it indexes through the box's Value; it indexed the box itself
// (CS0021). The parameter's own name stays the deref alias. Behavioral TypeParamPointerCoreConv runs them against Go.
func TestTypeParamPointerIndexedThroughItsBox(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/nestidx\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type cell struct{ in [2]int }

func tilde[P ~*[2][3]int](p P) { q := &p[1][2]; *q = 7 }

func exact[P *[2][3]int](p P) { q := &p[1][2]; *q = 8 }

func field[P *[2]cell](p P) { q := &p[1].in[1]; *q = 6 }

func reach[P *[3]int](ps []P, pp *P) int {
	ps[0][1] = 50
	(*pp)[2] = 9
	return ps[0][1]
}

func local[P *[3]int](p P) int {
	q := p
	q[0] = 4
	return q[0] + p[0]
}

func main() {
	var a [2][3]int
	var c [2]cell
	x := [3]int{}
	px := &x
	tilde(&a)
	exact(&a)
	field(&c)
	_ = reach([]*[3]int{&x}, &px) + local(&x)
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "nestidx", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"    var q = (p?.Box).at<array<nint>>(1).at<nint>(2);\n", // two levels deep, one core pointer type
		"    var q = p.at<array<nint>>(1).at<nint>(2);\n",        // two levels deep, erased
		"    var q = p.at<cell>(1).at(cell.Ꮡin, 1);\n",           // an array field of an element, erased
		"    ps[0].Value[1] = 50;\n",                             // a slice element
		"    (pp).Value[2] = 9;\n",                               // through a pointer to P
		"    q.Value[0] = 4;\n",                                  // a local copy
		"    return q.Value[0] + p[0];\n",                        // the parameter's own name is the deref alias
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an index through a pointer-to-array type parameter changed: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}

// TestTypeParamPointerSlicedAndConvertedThroughItsBox guards three more routes of an erased `[P *[3]int]` value: a
// slice expression of it reached other than by its own name slices the array through the box (`ps[0].slice()`), as a
// plain pointer-to-array box is sliced; the own name converted to its plain pointer type is the identity, its box
// (`(Ꮡp).Value[1]`), and the core form converts through ICorePointer (`p?.Box`); and the address of the parameter
// itself declares its boxed local once. Behavioral TypeParamPointerCoreConv runs the shapes against Go.
func TestTypeParamPointerSlicedAndConvertedThroughItsBox(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertErasedFixture(t, "slicedconv", `package main

func other[P *[3]int](ps []P, pp *P) int {
	s := ps[0][:]
	t := (*pp)[1:]
	return len(s) + len(t)
}

func own[P *[3]int](p P) int { return len(p[:]) + p[0] }

func conv[P *[3]int](p P) int {
	(*[3]int)(p)[1] = 41
	return (*[3]int)(p)[1] + p[0]
}

func convTilde[P ~*[3]int](p P) int { return (*[3]int)(p)[0] }

func taken[P *[3]int](p P, o P) int {
	pp := &p
	*pp = o
	return p[0]
}

func main() {
	x := [3]int{}
	px := &x
	_ = other([]*[3]int{&x}, &px) + own(&x) + conv(&x) + convTilde(&x) + taken(&x, &x)
}
`)

	for _, want := range []string{
		"var s = ps[0].slice();",                 // a slice element, sliced through its box
		"var t = ((pp)).slice(1);",               // through a pointer to P
		"return len(p[..]) + p[0];",              // the own name is the array and is sliced directly
		"(Ꮡp).Value[1] = 41;",                    // the own name converted to *[3]int is its box
		"return (p?.Box).Value[0];",              // the core form converts through ICorePointer
		"ref var p = ref heap(pʗp, out var Ꮡp);", // the address of the parameter: its boxed local
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	for _, broken := range []string{"ps[0][..]", "(pp)[1..]", "(ж<array<nint>>)(p)"} {
		if strings.Contains(mainCs, broken) {
			t.Errorf("main.cs still carries the broken form %q:\n%s", broken, mainCs)
		}
	}

	if got := strings.Count(mainCs, "ref var p = ref heap("); got != 1 {
		t.Errorf("the address of an erased parameter declares its local %d times, want once:\n%s", got, mainCs)
	}

	if strings.Contains(mainCs, "ref var p = ref Ꮡp.DerefOrNull();\n    ref var p") {
		t.Errorf("the address of an erased parameter declares p twice:\n%s", mainCs)
	}
}
