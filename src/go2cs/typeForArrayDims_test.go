// typeForArrayDims_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards queue item D (COORD ruling 2026-12-07): reflect.TypeFor[X]() at a concrete X holding an unnamed array
// the typed nil's walk reaches emits Go's own body, TypeOf((*X)(nil)).Elem(), with the nil carrying X's array
// lengths. Every other X keeps reflect.TypeFor<X>() byte for byte: a named array, a type parameter, an array in
// a map key or a struct field, and an X with no array at all. ReflectTypeForArrayDims is the run-time half.

package main

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const typeForArrayDimsFixture = `package dims

type quad [4]int32

type gen[T any] struct{ f [4]T }

var (
	unnamed     [4]int32
	nested      [2][3]byte
	pointer     *[4]int32
	slice       [][4]int32
	mapValue    map[string][4]int32
	channel     chan [3]byte
	viaNamed    [2]quad
	viaNamedPtr [2]*quad
	named       quad
	namedSlice  []quad
	mapKey      map[[2]int]bool
	mapKeyPtr   *map[[3]byte]string
	mapKeyBoth  map[[2]int][3]byte
	mapKeyQuad  map[[2]quad]int
	mapKeySlice []map[[2]int]bool
	mapKeyField map[struct{ A [3]byte }]bool
	mapKeyInner map[string]map[[2]int]bool
	twoKeys     map[[3]int]map[[2]byte]string
	keyAndNamed map[[3]int]quad
	keyAndOfNamed map[[3]int][2]quad
	keyAndField map[[3]int]struct{ A [3]byte }
	keyFieldTwo map[struct{ A [3]byte }]map[[2]int]bool
	elemKeyTwo  map[string][5]map[[8]byte]int
	keyFieldElem map[struct{ A [3]bool }][3]byte
	elemOfNamed map[string][2]quad
	sliceTwo    []map[[3]int]map[[2]byte]string
	field       struct{ A [3]byte }
	fieldSlice  []struct{ A [3]byte }
	scalar      int32
)
`

func TestTypeForCarriesArrayDimsPredicate(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "dims.go", typeForArrayDimsFixture, 0)

	if err != nil {
		t.Fatal(err)
	}

	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("dims", fset, []*ast.File{file}, nil)

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		want bool
	}{
		{"unnamed", true},
		{"nested", true},
		// The pointer-to-unnamed case: the nil walk goes through the pointer.
		{"pointer", true},
		{"slice", true},
		{"mapValue", true},
		{"channel", true},
		// An unnamed array of a named one stays out: its nil would carry the named element's length,
		// which golib's reflect.New and Zero follow into the named element (COORD ruling (a)).
		{"viaNamed", false},
		{"viaNamedPtr", false},
		// A named array brings its own length; so does every container of it, which holds no unnamed array.
		{"named", false},
		{"namedSlice", false},
		// A map KEY reached through pointers alone rides the nil's key slot (nilArrayPtrKeyDims), whole arrays,
		// named elements included, with or without value lengths beside it.
		{"mapKey", true},
		{"mapKeyPtr", true},
		{"mapKeyBoth", true},
		{"mapKeyQuad", true},
		// A map reached through a slice or another map's value has no key slot to ride, and a key whose array is
		// a struct field is off the key's own walk: all three keep the refusal by name.
		{"mapKeySlice", false},
		{"mapKeyField", false},
		{"mapKeyInner", false},
		// A map's own element and key decide, as they do for its values, whatever else follows: a second map's key, a
		// named array, an unnamed array off the walk.
		{"twoKeys", true},
		{"keyAndNamed", true},
		{"keyAndOfNamed", true},
		{"keyAndField", true},
		{"elemKeyTwo", true},
		{"keyFieldElem", true},
		{"elemOfNamed", true},
		// Neither the element nor the key has a length of its own, or the map is below a slice.
		{"sliceTwo", false},
		{"keyFieldTwo", false},
		// A struct field is off the walk too.
		{"field", false},
		{"fieldSlice", false},
		{"scalar", false},
	}

	for _, tc := range cases {
		obj := pkg.Scope().Lookup(tc.name)

		if obj == nil {
			t.Fatalf("fixture has no %s", tc.name)
		}

		if got := typeForCarriesArrayDims(obj.Type()); got != tc.want {
			t.Errorf("%s (%s): got %v, want %v", tc.name, obj.Type(), got, tc.want)
		}
	}

	// A type parameter's dims are generic forwarding's (E), not the call site's: [4]T is out even though its
	// outer array is unnamed.
	genType := pkg.Scope().Lookup("gen").Type().(*types.Named).Underlying().(*types.Struct).Field(0).Type()

	if typeForCarriesArrayDims(genType) {
		t.Errorf("type parameter (%s): got true, want false", genType)
	}
}

func TestTypeForArrayDimsEmitsGoBody(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/typefor\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"reflect"
	r "reflect"
)

type quad [4]int32

func unnamed() reflect.Type   { return reflect.TypeFor[[4]int32]() }
func nested() reflect.Type    { return reflect.TypeFor[[2][3]byte]() }
func pointer() reflect.Type   { return reflect.TypeFor[*[4]int32]() }
func sliceOf() reflect.Type   { return reflect.TypeFor[[][4]int32]() }
func viaNamed() reflect.Type  { return reflect.TypeFor[[2]quad]() }
func aliased() reflect.Type   { return r.TypeFor[[4]int32]() }

func mapKey() reflect.Type    { return reflect.TypeFor[map[[2]int]bool]() }
func mapKeyBoth() reflect.Type { return reflect.TypeFor[map[[2]int][3]byte]() }
func twoKeys() reflect.Type { return reflect.TypeFor[map[[3]int]map[[2]byte]string]() }

// CONTROLS: a named array, a map under a slice, a struct field, a type parameter, no array.
func named() reflect.Type     { return reflect.TypeFor[quad]() }
func mapKeySlice() reflect.Type { return reflect.TypeFor[[]map[[2]int]bool]() }
func field() reflect.Type     { return reflect.TypeFor[struct{ A [3]byte }]() }
func generic[T any]() reflect.Type { return reflect.TypeFor[[4]T]() }
func scalar() reflect.Type    { return reflect.TypeFor[int32]() }

func main() {
	fmt.Println(unnamed(), nested(), pointer(), sliceOf(), viaNamed(), aliased())
	fmt.Println(mapKey(), mapKeyBoth(), twoKeys())
	fmt.Println(named(), mapKeySlice(), field(), generic[int](), scalar())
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "typefor", "main.cs"))

	for _, arm := range []struct {
		function, want string
	}{
		{"unnamed", "reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()"},
		{"nested", "reflect.TypeOf(ж<array<array<byte>>>.NilBoxOfDims(2L, 3L)).Elem()"},
		{"pointer", "reflect.TypeOf(ж<ж<array<int32>>>.NilBoxOfDims(4L)).Elem()"},
		{"sliceOf", "reflect.TypeOf(ж<slice<array<int32>>>.NilBoxOfDims(4L)).Elem()"},
		{"viaNamed", "reflect.TypeFor<array<quad>>()"},
		{"named", "reflect.TypeFor<quad>()"},
		{"mapKey", "reflect.TypeOf(ж<map<array<nint>, bool>>.NilBoxOfKeyDims([2L])).Elem()"},
		{"mapKeyBoth", "reflect.TypeOf(ж<map<array<nint>, array<byte>>>.NilBoxOfKeyDims([2L], 3L)).Elem()"},
		{"twoKeys", "reflect.TypeOf(ж<map<array<nint>, map<array<byte>, @string>>>.NilBoxOfKeyDims([3L])).Elem()"},
		{"mapKeySlice", "reflect.TypeFor<slice<map<array<nint>, bool>>>()"},
		{"scalar", "reflect.TypeFor<int32>()"},
	} {
		if body := firstLine(emittedFunction(t, mainCs, arm.function)); !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in:\n%s", arm.function, arm.want, body)
		}
	}

	// A generic's own declaration is not found by name (its C# name carries <T>), so read the whole file.
	if !strings.Contains(mainCs, "generic<T>() { return reflect.TypeFor<array<T>>(); }") {
		t.Errorf("generic: want today's TypeFor<array<T>> call in:\n%s", mainCs)
	}

	// The aliased import spells TypeOf with the callee's own qualifier, whatever the converter renders it as.
	if body := firstLine(emittedFunction(t, mainCs, "aliased")); !strings.Contains(body, ".TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()") || strings.Contains(body, "TypeFor") {
		t.Errorf("aliased: want the Go body under the alias's qualifier, got:\n%s", body)
	}

	// The struct field keeps today's call, whatever the converter names the lifted struct.
	if body := firstLine(emittedFunction(t, mainCs, "field")); !strings.Contains(body, "reflect.TypeFor<") || strings.Contains(body, "NilBoxOfDims") {
		t.Errorf("field: want today's TypeFor call, got:\n%s", body)
	}
}

// firstLine is a one-line declaration's own line: emittedFunction reads a body that ends in `}` on to the
// next line that is exactly `}`, which for an indented one-liner is the rest of the file.
func firstLine(body string) string {
	line, _, _ := strings.Cut(body, "\n")

	return line
}

// PINNED, out of scope (KnownIssues, "Reflection refuses the length of an unnamed array type built without a value";
// P3's step-1 FOUND 3, COORD ruling 2026-12-08T13:36:56Z): a DEFINED pointer to a map with an array key,
// `type PM *map[[2]int32]bool`, carries no key lengths, so a nil PM's reflect.TypeOf(pm).Elem().Key().Len() refuses
// where Go reads 2. Its declaration has no stamp. The defined map type itself, `type M map[[2]int32]bool`, was pinned
// here too until the T33 union met E2: P1's R-NADIM-ELEM stamps its declaration `/*key[2]*/`, which cures it (TypeFor
// of M and of *M, TypeOf(M{}) and TypeOf(&dm) read 2, measured at the E2 restack), so M is now the check's positive
// control. The control is also the same key on an unnamed map, whose literal records its key length. The cure, a
// declaration stamp, is a PREFIX comment or an attribute line, so the declaration is compared as a whole line with
// nothing stamped above it, and the check is shown to catch both shapes before it is trusted. The cure flips these
// asserts and goes with them.
func TestDefinedPointerToMapCarriesNoKeyLengthsYet(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertInlineArrayFixture(t, "definedmap", `package definedmap

import "reflect"

type M map[[2]int32]bool

type PM *map[[2]int32]bool

func Lens() (any, any, any, any) {
	unnamed := map[[2]int32]bool{}
	defined := M{}
	var pm PM
	return reflect.TypeOf(unnamed), reflect.TypeOf(defined), reflect.TypeFor[*M](), reflect.TypeOf(pm)
}
`)

	if !strings.Contains(cs, "GoReflect.WithMapKeyDims(new map<array<int32>, bool>{}, 2)") {
		t.Fatalf("the control: an unnamed map literal must record its key length; emitted:\n%s", cs)
	}

	const stampedM = "/*key[2]*/ partial struct M /*map[array<int32>, bool]*/;"
	if !hasWholeLine(cs, stampedM) {
		t.Fatalf("the control: the defined map type's declaration must carry its key stamp; emitted:\n%s", cs)
	}

	const declaration = "partial struct PM /*ж<map<array<int32>, bool>>*/;"

	// The check's own controls: a prefix stamp and an attribute line above the declaration must both read as stamped.
	for _, stamped := range []string{
		strings.Replace(cs, declaration, "/*key[2]*/ "+declaration, 1),
		strings.Replace(cs, declaration, "[GoMapKeyDims(2)]\n"+declaration, 1),
	} {
		if unstampedDeclaration(stamped, declaration) {
			t.Fatalf("the pin's control: a stamped declaration must not read as unstamped")
		}
	}

	if !unstampedDeclaration(cs, declaration) {
		t.Errorf("pinned: %q is today's whole declaration line, with no stamp above it; a change here may be the cure, so flip this pin; emitted:\n%s", declaration, cs)
	}

	if strings.Count(cs, "WithMapKeyDims") != 1 || strings.Contains(cs, "NilBoxOfKeyDims") {
		t.Errorf("pinned: only the unnamed literal carries a key length today; emitted:\n%s", cs)
	}
}

// hasWholeLine reports whether line is a whole line of cs, trimmed.
func hasWholeLine(cs string, line string) bool {
	for _, l := range strings.Split(cs, "\n") {
		if strings.TrimSpace(l) == line {
			return true
		}
	}

	return false
}

// unstampedDeclaration reports whether declaration is a whole line of cs, trimmed, and the line above it is not an
// attribute.
func unstampedDeclaration(cs string, declaration string) bool {
	lines := strings.Split(cs, "\n")

	for i, line := range lines {
		if strings.TrimSpace(line) != declaration {
			continue
		}

		return i == 0 || !strings.HasPrefix(strings.TrimSpace(lines[i-1]), "[")
	}

	return false
}
