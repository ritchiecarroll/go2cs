// erasedTypeArgument_test.go - Gbtc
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

// TestErasedTypeParamIsThePointerTypeWhereWritten guards an erased `[P *T]` wherever the source writes it: as a type
// argument (convIdent renders the TypeName as `ж<T>`), as the type of a generic struct's field that is dereferenced
// (convStarExpr), and as the element, key or value of a slice, array, struct, map or channel, where the value goes in
// as the box `Ꮡp` and not as its deref alias. One line per mechanism. Behavioral PointerCoreConstraints runs the
// shapes against Go.
func TestErasedTypeParamIsThePointerTypeWhereWritten(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/erasedarg\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type cell struct{ v int }

type slotOf[P *T, T any] struct{ p P }

type intSlot[P ~*int] struct{ p P }

func identity[T any](t T) T { return t }

func viaInt[P *int](p P) int {
	s := intSlot[P]{p: p}
	*s.p += 1
	return *s.p
}

func uses[P *cell](p P) int {
	(*p).v++
	q := identity[P](p)
	u := slotOf[P, cell]{p}
	s := []P{p, q}
	keys := map[P]int{p: 1}
	vals := map[int]P{1: p}
	keys[p] += 2
	ch := make(chan P, 1)
	ch <- p
	return len(s) + keys[p] + (*vals[1]).v + (*u.p).v
}

func main() {
	x := 1
	_ = viaInt(&x) + uses(&cell{v: x})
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

	mainCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "erasedarg", "main.cs")), "\r\n", "\n")

	for _, want := range []string{
		"    var s = new intSlot<ж<nint>>(p: Ꮡp);\n",         // a type argument, and a keyed struct field
		"    s.p.Value += 1;\n",                              // the deref of an erased-P field
		"    var q = identity<ж<cell>>(Ꮡp);\n",               // an explicit function type argument
		"    var u = new slotOf<ж<cell>, cell>(Ꮡp);\n",       // a positional struct field
		"    var s = slice<ж<cell>>([Ꮡp, q]);\n",             // a slice element
		"    var keys = new map<ж<cell>, nint>{[Ꮡp] = 1};\n", // a map literal key
		"    var vals = new map<nint, ж<cell>>{[1] = Ꮡp};\n", // a map literal value
		"    keys[Ꮡp] += 2;\n",                               // a map index key
		"    ch.ᐸꟷ(Ꮡp);\n",                                   // a channel send
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("an erased P lost its pointer form: want %q in main.cs:\n%s", want, mainCs)
		}
	}
}
