// pointerCoreTypeDynamic_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestUnerasedPointerCoreValuesConvert: a generic NAMED type's pointer-core type parameter is not erased and no
// witness carries it (`objectValues[T any, P interface{ *T; ObjectMarshaler }]`, the inline spelling of zap's, whose
// concrete pointer arrives from an importer), so it is a C# type parameter with no `where` clause. A *T bound for it takes the cast through object (P is
// ж<T> in every instantiation), and a P bound for a non-empty interface takes the run-time interface conversion, nil
// included. A methodless `[P *T]` on a generic type takes ICorePointer, so a *T bound for it is P.FromBox. A plain
// generic FUNCTION's erased P keeps its own route (the follow-up seat's axis).
func TestUnerasedPointerCoreValuesConvert(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/ptcoretype\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Marshaler interface{ Marshal() string }

func sink(m Marshaler) string { return m.Marshal() }

type values[T any, P interface {
	*T
	Marshaler
}] []T

func (os values[T, P]) Each() string {
	s := ""
	for i := range os {
		var p P = &os[i]
		s += sink(p)
	}
	return s
}

func (os values[T, P]) First() P { return &os[0] }

func (os values[T, P]) Last() Marshaler {
	var p P
	p = P(&os[len(os)-1])
	return p
}

func (os values[T, P]) Nil() Marshaler {
	var p P
	var m Marshaler = p
	return m
}

type Holder[P *T, T any] struct{ p P }

func (h Holder[P, T]) Set(v *T) Holder[P, T] {
	h.p = v
	return h
}

func (os values[T, P]) FirstMarshaler() Marshaler { return os.First() }

// Values is zap.ObjectValues: it returns an interface, so its own P is erased.
type Lister interface {
	Each() string
	FirstMarshaler() Marshaler
	Last() Marshaler
	Nil() Marshaler
}

func Values[T any, P interface {
	*T
	Marshaler
}](vs []T) Lister {
	return values[T, P](vs)
}
`)

	// Nothing in lib instantiates values at a pointer (the concrete pointer arrives from importers), and under the
	// inline spelling the shape witness's predicate is the package's own, so it never keeps values, and its P stays an
	// unerased C# type parameter. zap's named spelling is witnessed from its exported declaration instead
	// (TestShapeWitnessNamedPointerMethodIsIntrinsic); the behavioral row PointerCoreTypeDynamic runs this one end to
	// end.
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/ptcoretype/lib"

var _ lib.Lister

func main() {}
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

	libPath := ""

	_ = filepath.WalkDir(options.go2csPath, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() == "lib.cs" {
			libPath = path
		}

		return nil
	})

	if libPath == "" {
		t.Fatalf("lib.cs was not emitted under %s", options.go2csPath)
	}

	lib := readGenerated(t, libPath)

	for _, arm := range []struct{ name, want string }{
		{"a *T declared as P is cast through object", "P p = (P)(object)(Ꮡ(os, i));"},
		{"a P argument for a non-empty interface converts at run time", "sink(((any)(p).OrTypedNilOf())?._<Marshaler>())"},
		{"a *T returned as P is cast through object", "return (P)(object)(Ꮡ(os, 0));"},
		{"a nil P declared as the interface keeps its typed nil", "Marshaler m = ((any)(p).OrTypedNilOf())?._<Marshaler>();"},
		{"an explicit conversion P(&x) is the one cast", "p = ((P)(object)(Ꮡ(os, len(os) - 1)));"},
		{"a methodless pointer core on a type converts through FromBox", "h.p = P.FromBox(v);"},
	} {
		if !strings.Contains(lib, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	// The declaration, return and conversion routes can each meet one value: it is cast once.
	for _, doubled := range []string{"(P)(P)", "(P)(object)((P)(object)", "P.FromBox(P.FromBox("} {
		if strings.Contains(lib, doubled) {
			t.Errorf("a value was cast twice: %s", doubled)
		}
	}

	if t.Failed() {
		t.Logf("lib.cs:\n%s", lib)
	}
}
