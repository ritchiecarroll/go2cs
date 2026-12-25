// zeroValueDimsStamp_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards slice-array-addr-dims M2 (COORD ruling 2026-12-07T07:20Z): a box the converter mints holding the
// ZERO of a slice, map or channel with arrays on its element chain carries their lengths, and a zero-valued
// pointer-to-array local is the typed nil that carries its own. The two stamped forms are golib's
// `heap<T>(out ж<T>, params long[])` and `@newOfDims<T>(params long[])`; the controls keep every other box
// byte-identical: no array on the chain, a value-holding box, a pointer that is not to an array.
//
// The BINDING arm: `heap<T>(out var Ꮡx, 4L)` must bind the dims overload and not an existing one. golib's
// other two heap forms are `heap<T>(out ж<T>)` and `heap<T>(T, out ж<T>)`, and neither takes an argument
// after its `out`, so the emitted text binds the new overload exactly when the literals follow the `out`
// argument and golib declares one heap overload with a `params long[]` after it. Both halves are read here,
// the second off golib's own source; GolibTests' ZeroValueDimsStampTests is the run-time half.

package main

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const zeroValueBoxDimsFixture = `package dims

type Named [][4]int32
type NamedMap map[string]Named
type L []L
type plain []int32
type rec struct{ a [4]int32 }

var (
	slice      [][4]int32
	sliceNest  [][2][3]int32
	mapValue   map[string][4]int32
	mapKeyOnly map[[4]int32]int
	chanArray  chan [5]byte
	slicePtr   []*[4]int32
	named      Named
	namedMap   NamedMap
	cycle      L
	ints       []int32
	plainNamed plain
	records    []rec
	array      [4]int32
	pointer    *[4]int32
	scalar     int32
)
`

func TestZeroValueBoxDimsWalksContainerPointees(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "dims.go", zeroValueBoxDimsFixture, 0)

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
		want []int64
	}{
		{"slice", []int64{4}},
		{"sliceNest", []int64{2, 3}},
		{"mapValue", []int64{4}},
		{"chanArray", []int64{5}},
		{"slicePtr", []int64{4}},
		// A NAMED container is seen through, at the top and below it: nilPointeeDims stops there.
		{"named", []int64{4}},
		{"namedMap", []int64{4}},
		// A named type that reaches itself again is walked once.
		{"cycle", nil},
		// Elem() of a map is its value, so the key's array is not walked.
		{"mapKeyOnly", nil},
		{"ints", nil},
		{"plainNamed", nil},
		// A named struct brings its own descriptor; its fields' dims ride their declaring type.
		{"records", nil},
		// Not a container: an array has a value to measure and its own heap form, a pointer is a nil's cargo.
		{"array", nil},
		{"pointer", nil},
		{"scalar", nil},
	}

	for _, tc := range cases {
		obj := pkg.Scope().Lookup(tc.name)

		if obj == nil {
			t.Fatalf("fixture has no %s", tc.name)
		}

		if got := zeroValueBoxDims(obj.Type()); !slices.Equal(got, tc.want) {
			t.Errorf("%s (%s): got %v, want %v", tc.name, obj.Type(), got, tc.want)
		}
	}
}

// convertZeroValueDimsStampFixture converts the one fixture the emission arms read.
func convertZeroValueDimsStampFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dimsstamp\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Named [][4]int32

type L []L

func sink(args ...any) { fmt.Println(len(args)) }

// I9-NILPTR-DIMS: an explicit nil is the same zero; a nil read from a field reaches the interface boundary
// with its lengths; a map made empty records its array lengths on its store. Controls: a plain pointer field,
// a map with no array on either side. Declared first: emittedFunction reads a body to the end of the class.
type holder struct{ p *[2]int8; q *int32 }

var pkgNil *[6]int32 = nil
var pkgZero *[5]uint16

func assignedNil() { var p *[4]int32 = nil; sink(p) }
func fieldNil()    { var h holder; sink(h.p) }
func mapLiteral()  { sink(map[string][4]int32{}) }
func mapMake()     { sink(make(map[[8]byte]bool)) }

// Under an ALIAS of a map type the expression names the alias, a C# alias of the same map<K, V>, and records as well.
type aliasSet = map[[8]byte]bool
type aliasRows = map[string][4]int32
func aliasLiteral() { sink(aliasRows{}) }
func aliasMake()    { sink(make(aliasSet)) }

func plainField()  { var h holder; sink(h.q) }
func plainMap()    { sink(map[string]int32{}) }

// STAMPED: the zero-holding heap box of a slice, a map, a named slice and a nested chain.
func heapSlice()  { var s [][4]int32; sink(&s) }
func heapMap()    { var m map[string][4]int32; sink(&m) }
func heapNamed()  { var n Named; sink(&n) }
func heapNested() { var g [][2][3]int32; sink(&g) }

// STAMPED: new of the same shape.
func newSlice() { sink(new([][4]int32)) }

// STAMPED: the zero of a pointer-to-array local is the typed nil.
func nilArrayPtr() { var p *[4]int32; sink(p) }

// STAMPED: a named result is the same zero, through the shared zero-value ladder.
func namedArrayPtr() (q *[4]int32) { sink(q); return }

// CONTROLS: no array on the chain, a self-reaching named slice, a value-holding box, new of a plain slice,
// a pointer that is not to an array.
func heapPlain()   { var s []int32; sink(&s) }
func heapCycle()   { var l L; sink(&l) }
func heapValued()  { s := [][4]int32{{1}}; sink(&s) }
func newPlain()    { sink(new([]int32)) }
func plainPtr()    { var p *int32; sink(p) }

func main() {
	heapSlice(); heapMap(); heapNamed(); heapNested(); newSlice(); nilArrayPtr()
	heapPlain(); heapCycle(); heapValued(); newPlain(); plainPtr(); namedArrayPtr()
	assignedNil(); fieldNil(); mapLiteral(); mapMake(); aliasLiteral(); aliasMake(); plainField(); plainMap(); sink(pkgNil, pkgZero)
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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "dimsstamp", "main.cs"))
}

func TestZeroValueBoxesCarryTheirArrayDims(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertZeroValueDimsStampFixture(t)

	for _, arm := range []struct {
		function, want string
	}{
		{"heapSlice", "ref var s = ref heap<slice<array<int32>>>(out var Ꮡs, 4L);"},
		{"heapMap", "ref var m = ref heap<map<@string, array<int32>>>(out var Ꮡm, 4L);"},
		{"heapNamed", "ref var n = ref heap<Named>(out var Ꮡn, 4L);"},
		{"heapNested", "ref var g = ref heap<slice<array<array<int32>>>>(out var Ꮡg, 2L, 3L);"},
		{"newSlice", "@newOfDims<slice<array<int32>>>(4L)"},
		{"nilArrayPtr", "ж<array<int32>> p = ж<array<int32>>.NilBoxOfDims(4L);"},
		{"namedArrayPtr", "ж<array<int32>> q = ж<array<int32>>.NilBoxOfDims(4L);"},
		{"heapPlain", "ref var s = ref heap<slice<int32>>(out var Ꮡs);"},
		{"heapCycle", "ref var l = ref heap<L>(out var Ꮡl);"},
		{"newPlain", "@new<slice<int32>>()"},
		{"plainPtr", "ж<int32> p = default;"},
		{"assignedNil", "ж<array<int32>> p = ж<array<int32>>.NilBoxOfDims(4L);"},
		{"fieldNil", "h.p.OrTypedNil(2L)"},
		{"mapLiteral", "GoReflect.WithMapElemDims(new map<@string, array<int32>>{}, 4)"},
		{"mapMake", "GoReflect.WithMapKeyDims(new map<array<byte>, bool>(), 8)"},
		{"aliasLiteral", "GoReflect.WithMapElemDims(new aliasRows{}, 4)"},
		{"aliasMake", "GoReflect.WithMapKeyDims(new aliasSet(), 8)"},
		{"plainField", "h.q.OrTypedNil()"},
	} {
		if body := emittedFunction(t, mainCs, arm.function); !strings.Contains(body, arm.want) {
			t.Errorf("%s: want %q in:\n%s", arm.function, arm.want, body)
		}
	}

	if body := emittedFunction(t, mainCs, "plainMap"); strings.Contains(body, "WithMap") {
		t.Errorf("plainMap: a map with no array on either side records nothing, got:\n%s", body)
	}

	for _, want := range []string{
		"ж<array<int32>> pkgNil = ж<array<int32>>.NilBoxOfDims(6L);",
		"ж<array<uint16>> pkgZero = ж<array<uint16>>.NilBoxOfDims(5L);",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("package variable: want %q in main.cs", want)
		}
	}

	// A value-holding box is folded into heap<T>(value, out …), which has no dims overload. The value may be, or
	// become, a nil that names no length, so the address passes the lengths where it enters an interface.
	if body := emittedFunction(t, mainCs, "heapValued"); !strings.Contains(body, "out var Ꮡs);") || !strings.Contains(body, "sink(Ꮡs.OrTypedNil(4L));") {
		t.Errorf("heapValued: want the unstamped value form and the stamped address, got:\n%s", body)
	}

	// CONTROLS: the address of a slice with no array, and of a named container, which carries its own lengths.
	for _, arm := range []struct{ function, want string }{
		{"heapPlain", "sink(Ꮡs);"},
		{"heapNamed", "sink(Ꮡn);"},
	} {
		if body := emittedFunction(t, mainCs, arm.function); !strings.Contains(body, arm.want) {
			t.Errorf("%s: want the bare address %q, got:\n%s", arm.function, arm.want, body)
		}
	}
}

// heapOverloadRe reads golib's heap declarations: the parameter list of each `ref T heap<T>(…)`.
var heapOverloadRe = regexp.MustCompile(`public static ref T heap<T>\(([^)]*)\)`)

func TestZeroValueDimsStampBindsGolibsDimsOverloads(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "core", "golib", "builtin.cs"))

	if err != nil {
		t.Skipf("golib's builtin.cs is not beside this test's source: %v", err)
	}

	text := string(source)
	var afterOut []string

	for _, match := range heapOverloadRe.FindAllStringSubmatch(text, -1) {
		params := strings.Split(match[1], ",")
		last := strings.TrimSpace(params[len(params)-1])

		// The out argument is not last: something follows it, which is the only shape `(out var Ꮡx, 4L)` binds.
		if !strings.HasPrefix(last, "out ") {
			afterOut = append(afterOut, match[1])
		}
	}

	if len(afterOut) != 1 || !strings.Contains(afterOut[0], "out ж<T> pointer, params long[] dims") {
		t.Errorf("golib must declare exactly one heap<T> overload taking arguments after its out: "+
			"heap<T>(out ж<T>, params long[]), which the stamped emission binds; found %q", afterOut)
	}

	if !strings.Contains(text, "public static ж<T> @newOfDims<T>(params long[] dims)") {
		t.Errorf("golib must declare @newOfDims<T>(params long[]), which new([][4]int32) emits")
	}
}
