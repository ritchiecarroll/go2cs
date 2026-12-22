// definedContainerDims_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards R-NADIM-ELEM's converter half: a DEFINED slice, map or channel type whose element chain reaches an
// unnamed array carries the array lengths on its own declaration (the dims comment, re-emitted by go2cs-gen
// as [GoArrayDims]), and a defined map whose KEY reaches one carries the key dims comment (`/*key[2]*/`,
// re-emitted as [GoMapKeyDims]). golib's synthType reads both as the type's own descriptor cargo; the
// ReflectDefinedContainerDims behavioral row is the end-to-end proof. The controls hold every shape that
// answers its own lengths byte-identical.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefinedContainersCarryTheirOwnArrayDims(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dcd\n\ngo 1.23\n")

	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type quad [4]int32

type S [][3]int
type SP []*[2][3]int
type MS map[string][]*[3]int
type MK map[[2]int]int
type MKS map[[2]int][3]int
type C chan [3]int
type SQ2 [][2]quad
type GL[T any] [][3]int

type S2 []S
type SQ []quad
type GS[T any] [][3]T
type Plain []int
type FR func() [3]int
type SM []map[[2]int]bool
type SF []func([2]int)
type SA [][2]map[[3]int]bool
type AM [2]map[[3]int]bool
type CK chan []*map[[2]int]bool
type MV map[string]map[[2]int]bool

type PF struct {
	M map[[3]int]bool
	F []map[[2]int]bool
	A [2]map[[4]int]bool
}

func main() {
	fmt.Println(len(S{}), len(SP{}), len(MS{}), len(MK{}), len(MKS{}), cap(make(C)), len(SQ2{}), len(GL[int]{}))
	fmt.Println(len(S2{}), len(SQ{}), len(GS[int]{}), len(Plain{}), FR(nil) == nil, len(SM{}), len(SF{}), len(SA{}), len(AM{}), cap(make(CK)), len(MV{}), PF{}.M == nil)
	fs := []map[[2]int]bool{}
	fm := make([][]map[[5]int]bool, 1)
	fc := make(chan map[[7]int]bool)
	fmt.Println(len(fs), len(fm), cap(fc))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dcd", "main.cs"))

	for _, want := range []string{
		`/*[3]*/ partial struct S /*[]array<nint>*/;`,
		`/*[2][3]*/ partial struct SP /*[]ж<array<array<nint>>>*/;`,
		`/*[3]*/ partial struct MS /*map[@string, slice<ж<array<nint>>>]*/;`,
		`/*key[2]*/ partial struct MK /*map[array<nint>, nint]*/;`,
		`/*key[2]*/ /*[3]*/ partial struct MKS /*map[array<nint>, array<nint>]*/;`,
		`/*[3]*/ partial struct C /*chan array<nint>*/;`,
		// The walk stops at the named element: [2] is SQ2's own, quad's 4 is quad's.
		`/*[2]*/ partial struct SQ2 /*[]array<quad>*/;`,
		// A generic declaration whose chain is concrete spells the same lengths for every instantiation.
		`/*[3]*/ partial struct GL<T> /*[]array<nint>*/;`,
		// A slice, array or channel carries the KEY dims of the first map its element chain reaches, ahead of
		// its element dims: golib hands both down to that map (abi.Elem).
		`/*key[2]*/ partial struct SM /*[]map<array<nint>, bool>*/;`,
		`/*key[3]*/ /*[2]*/ partial struct SA /*[]array<map<array<nint>, bool>>*/;`,
		`/*key[3]*/ partial struct AM /*[2]map<array<nint>, bool>*/;`,
		`/*key[2]*/ partial struct CK /*chan slice<ж<map<array<nint>, bool>>>*/;`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	// CONTROLS: a named element answers its own lengths (S2 over S, SQ over quad), and a chain that reaches no
	// unnamed array stamps nothing.
	for _, want := range []string{
		"\npartial struct S2 /*[]S*/;",
		"\npartial struct SQ /*[]quad*/;",
		"\npartial struct Plain /*[]nint*/;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("control: want %q unchanged in main.cs:\n%s", want, mainCs)
		}
	}

	// PINS, known issue "A defined container's inner array reports length 0 through reflect when a type parameter,
	// a func or another map holds it" (docs/KnownIssues.md). A chain that ends at a TYPE PARAMETER stamps nothing,
	// because GS[[2]int] would need [3, 2] and the declaration can only spell [3], so TypeFor[GS[int]]().Elem().Len()
	// reads 0 (Go 3). A func inside the chain has no type-level slot for its parameters' lengths, so
	// TypeFor[SF]().Elem().In(0).Len() reads 0 (Go 2). A map reached through another map's VALUE has no key slot
	// (the outer map's is its own key's), so TypeFor[MV]().Elem().Key().Len() reads 0 (Go 2). A cure turns the
	// matching line red.
	for _, want := range []string{
		"\npartial struct GS<T> /*[]array<T>*/;",
		"\npartial struct SF /*[]Action<array<nint>>*/;",
		"\npartial struct MV /*map[@string, map<array<nint>, bool>]*/;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("pin: want %q declared with no dims (see the KnownIssues entry):\n%s", want, mainCs)
		}
	}

	// A struct FIELD's slice or array of maps carries the key dims of the map its element holds, written before that
	// map's key type argument where a map field's own are (M), so TypeFor[PF]().Field(1).Type.Elem().Key().Len()
	// reads 2 and Field(2)'s 4, as Go does (P1-FIELD-ELEM-MAPKEY-DIMS; the row ReflectFieldElemMapKeyDims).
	for _, want := range []string{
		"public map</*[3]*/ array<nint>, bool> M;",
		"public slice<map</*[2]*/ array<nint>, bool>> F;",
		"public array<map</*[4]*/ array<nint>, bool>> A = new(2);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	// An UNNAMED slice's creation records the key dims of the map its element chain reaches, and a channel's cargo
	// carries them, so a value with no map in hand names the descriptor the field names (P3's CHANGES item 1).
	for _, want := range []string{
		"var fs = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2);",
		"var fm = GoReflect.WithElemKeyDims(new slice<slice<map<array<nint>, bool>>>(1), 5);",
		"var fc = new channel<map<array<nint>, bool>>(0, ChanCargo.Of(null, null, new nint[] { 7 }));",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}

	// PIN, known issue R-FUNCRESULT-DIMS (docs/KnownIssues.md): a func TYPE's array result carries no dims, so
	// reflect.TypeFor[FR]().Out(0).Len() refuses the length by name ("the length of [?]int is not known") where Go
	// reads 3; a func VALUE reads Go's length (reflect.TypeOf(FR(f)) is 3). A cure stamps the result and turns this
	// red, with GolibTests FuncResultDimsPinTests.
	if !strings.Contains(mainCs, "public delegate array<nint> FR();") {
		t.Errorf("pin R-FUNCRESULT-DIMS: want FR's result emitted with no dims:\n%s", mainCs)
	}
}

// TestDefinedContainerOfAForeignTypedMapNamesTheMap pins the element of a defined slice, array or channel whose element
// is a map holding a type of a package with a slash in its path. The comment go2cs-gen reads lost the map (grpc's
// `type intermediateBalancerConfig []map[string]json.RawMessage`), so ranging the type was CS1503 and CS8130.
// DefinedOverForeignNamedSlice is the row that builds and runs it.
func TestDefinedContainerOfAForeignTypedMapNamesTheMap(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dcm\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "raw", "raw.go"), "package raw\n\ntype Message []byte\n\ntype Key int\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/dcm/raw"

type own []byte

type S []map[string]raw.Message
type A [2]map[raw.Key]*raw.Message
type N []map[string]map[raw.Key]int
type O []map[string]own

type box[T any] struct{ v T }

type B []map[string]box[raw.Message]
type P []map[string][]box[map[int]*raw.Message]

func main() {
	println(len(S{}), len(A{}), len(N{}), len(O{}), len(B{}), len(P{}))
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dcm", "main.cs"))

	for _, want := range []string{
		"partial struct S /*[]map<@string, global::go.example.com.dcm.raw_package.Message>*/;",
		"partial struct A /*[2]map<global::go.example.com.dcm.raw_package.Key, ж<global::go.example.com.dcm.raw_package.Message>>*/;",
		"partial struct N /*[]map<@string, map<global::go.example.com.dcm.raw_package.Key, nint>>*/;",
		// A generic type of the package itself reaches one through its type argument.
		"partial struct B /*[]map<@string, box<global::go.example.com.dcm.raw_package.Message>>*/;",
		"partial struct P /*[]map<@string, slice<box<map<nint, ж<global::go.example.com.dcm.raw_package.Message>>>>>*/;",
		// CONTROL: a map of the package's own type keeps its spelling.
		"partial struct O /*[]map<@string, own>*/;",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("want %q in main.cs:\n%s", want, mainCs)
		}
	}
}
