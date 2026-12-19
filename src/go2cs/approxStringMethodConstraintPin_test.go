// approxStringMethodConstraintPin_test.go - Gbtc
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

// TestApproxStringMethodConstraintEmissionPinned pins what the converter writes for a constraint with a method and
// a type term (`interface{ ~string; String() string }`) instantiated at a defined type that has the method. The
// constraint lifts to a generic interface over its implementer, so the record names it with the type argument
// (`GoImplement(typeof(Mode), typeof(Stringer<Mode>))`, the typeof form because the interface inherits static operators), and the term keeps the surface it has without methods beside it (IByteSeq for a
// string term, ISlice for a slice term). The inline spelling records its lift (`inline_T<Mode>`) the same way. Before the cure the record was written bare and the emission did not compile;
// the behavioral guard is ApproxStringMethodConstraint.
func TestApproxStringMethodConstraintEmissionPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/approxmethod\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Stringer interface {
	~string
	String() string
}

type Mode string

func (m Mode) String() string { return "mode " + string(m) }

func show[T Stringer](t T) string { return t.String() }

func inline[T interface {
	~string
	String() string
}](t T) string {
	return t.String()
}

type Ints []int

func (s Ints) Len() int { return len(s) }

type Lener interface {
	~[]int
	Len() int
}

func first[T Lener](t T) int { return t[0] + t.Len() }

type Pair [2]int

func (p Pair) Equal(o Pair) bool { return p == o }

func oneSelf[T interface {
	~[2]int
	Equal(T) bool
}](a, b T) bool {
	return a.Equal(b)
}

type equaler[T any] interface {
	~[2]int
	Equal(T) bool
}

func namedSelf[T equaler[T]](a, b T) bool { return a.Equal(b) }

type Rank int

func (r Rank) Less(o Rank) bool { return r < o }

type lesser[T any] interface {
	~int
	Less(T) bool
}

func top[T lesser[T]](a, b T) T {
	if a.Less(b) || a < b {
		return b + 1
	}
	return a
}

func topInline[T interface {
	~int
	Less(T) bool
}](a, b T) T {
	return a * b
}

func main() {
	fmt.Println(show(Mode("a")), inline(Mode("b")), first(Ints{1}), oneSelf(Pair{}, Pair{}), namedSelf(Pair{}, Pair{}))
	fmt.Println(top(Rank(1), Rank(2)), topInline(Rank(2), Rank(3)))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "approxmethod")
	info := readGenerated(t, filepath.Join(dir, "package_info.cs"))
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct {
		name, text, want string
	}{
		{"the constraint lifts to a generic interface", info, "partial interface Stringer<ΔT>"},
		{"the type parameter is constrained by it and by the byte sequence", main, "where T : Stringer<T>, IByteSeq<T, byte>, new()"},
		{"the record names it with its type argument", info, "[assembly: GoImplement(typeof(Mode), typeof(Stringer<Mode>))]"},
		{"the inline spelling's record names its lift with the type argument", info, "[assembly: GoImplement(typeof(Mode), typeof(inline_T<Mode>))]"},
		{"a slice term beside a method keeps its slice surface", main, "where T : Lener<T>, ISlice<nint>, ISupportMake<T>, ISliceWrap<T, nint>, new()"},
		{"an inline constraint whose method names T takes no second <T>", main, "where T : oneSelf_T<T>, IArray<nint>, new()"},
		{"a generic named constraint is spelled as C# and takes no second <T>", main, "where T : equaler<T>, IArray<nint>, new()"},
		{"the inline self-naming constraint is recorded per type argument", info, "[assembly: GoImplement<Pair, oneSelf_T<Pair>>]"},
		{"the named generic constraint is recorded per type argument", info, "[assembly: GoImplement<Pair, equaler<Pair>>]"},
		{"a generic named constraint over a numeric term carries the term's operators in the clause", main, "where T : lesser<T>, IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>"},
		{"its comparison operators come with it", main, "IComparisonOperators<T, T, bool>, new()"},
		{"the inline self-naming constraint over a numeric term carries them too", main, "where T : topInline_T<T>, IAdditionOperators<T, T, T>"},
	} {
		if !strings.Contains(arm.text, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("package_info.cs:\n%s\nmain.cs:\n%s", info, main)
	}
}

// TestApproxStringMethodConstraintImporterDoesNotReRecord pins that a package converting a value of another
// package's type at that package's method-and-term constraint does not record the pair when the declaring
// package already records it (the typeof form, read back by parseExportedValueImplementLines and keyed on
// the interface without its implementer argument). A second record made go2cs-gen compose a value adapter
// class in the importer, which cannot implement the term's static operators. The behavioral guard is
// ApproxStringMethodConstraintImport.
func TestApproxStringMethodConstraintImporterDoesNotReRecord(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/approximport\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Kind string

func (k Kind) String() string { return "kind " + string(k) }

type Stringer interface {
	~string
	String() string
}

func Show[T Stringer](t T) string { return t.String() }

var Default = Show(Kind("d"))
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/approximport/lib"
	"fmt"
)

func main() {
	fmt.Println(lib.Show(lib.Kind("k")))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "approximport")
	libInfo := readGenerated(t, filepath.Join(dir, "lib", "package_info.cs"))
	mainInfo := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	if want := "[assembly: GoImplement(typeof(Kind), typeof(Stringer<Kind>))]"; !strings.Contains(libInfo, want) {
		t.Errorf("the library does not record its own pair: missing %s", want)
	}

	for _, line := range strings.Split(mainInfo, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "[assembly: GoImplement") && strings.Contains(line, "Kind") {
			t.Errorf("the importer records the library's pair again: %s", strings.TrimSpace(line))
		}
	}

	if t.Failed() {
		t.Logf("lib/package_info.cs:\n%s\npackage_info.cs:\n%s", libInfo, mainInfo)
	}
}

// TestApproxConstraintOpenShapesPinned pins two shapes beside a type-term constraint, both cured. An alias of the
// constraint used as a constraint (`type S2 = Stringer`, `[T S2]`) emitted `global using S2 = …Stringer;`, the generic
// interface without its type argument, and `where T : S2`, which did not compile; a constraint now reads through the
// alias to the interface it names (constraintDeclaredTarget), and the alias is a one-line comment, so its arms pin
// the `// type S2 = Stringer` comment and the same clause the constraint's own name gets. The other, a value of the
// type parameter converted to an interface its methods satisfy, is cured by the type-parameter route
// (interfaceConversion.go, typeParamReachesInterface; H's typeparam-iface-conv seat), and its arm pins the cured
// form, the run-time interface assert.
func TestApproxConstraintOpenShapesPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/approxopen\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Mode string

func (m Mode) String() string { return "mode " + string(m) }

type Stringer interface {
	~string
	String() string
}

type S2 = Stringer

func viaAlias[T S2](t T) string { return t.String() }

func toIface[T Stringer](t T) string {
	var s fmt.Stringer = t
	return s.String()
}

func main() {
	fmt.Println(viaAlias(Mode("a")), toIface(Mode("b")))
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

	main := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "approxopen", "main.cs")), "\r\n", "\n")

	for _, arm := range []struct{ name, want string }{
		{"the alias is a one-line comment", "// type S2 = Stringer\n"},
		{"a constraint written through the alias is the interface it names", "internal static partial @string viaAlias<T>(T t)\n    where T : Stringer<T>, IByteSeq<T, byte>, new()\n"},
		{"the interface conversion goes through the run-time interface assert", "fmt.Stringer s = ((any)(t).OrTypedNilOf())?._<fmt.Stringer>();"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %q", arm.name, arm.want)
		}
	}

	if strings.Contains(main, "global using S2") || strings.Contains(main, "where T : S2") {
		t.Errorf("the alias is still declared or named as a C# type")
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// TestForwardedInlineLiftNamingAnotherParameterPinned pins a Known issue: a type parameter forwarded from one generic
// to another whose inline constraints both name ANOTHER type parameter. Each declaration lifts its own interface
// (`outerK_T<K>`, `innerK_T<K>`), because a lift that captures a parameter is keyed by its declaration and never
// shared by text, so the forwarding call `innerK<K, T>(v)` asks `T : innerK_T<K>` of a T known only as `outerK_T<K>`
// (CS0314). A cure shares the lift when the text and the captured parameters agree by position, and turns this pin.
// docs/KnownIssues.md, "A constraint with a method and a type term does not compile", names the shape.
func TestForwardedInlineLiftNamingAnotherParameterPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/forwardlift\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Pair [2]int

func (p Pair) Key() int { return p[0] }

func innerK[K comparable, T interface {
	~[2]int
	Key() K
}](v T) K {
	return v.Key()
}

func outerK[K comparable, T interface {
	~[2]int
	Key() K
}](v T) K {
	return innerK[K](v)
}

func main() {
	fmt.Println(outerK[int](Pair{5, 0}))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "forwardlift")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, arm := range []struct {
		name, want string
	}{
		{"the callee constrains T by its own lift", "where T : innerK_T<K>, IArray<nint>, new()"},
		{"the caller constrains T by a second lift of the same text", "where T : outerK_T<K>, IArray<nint>, new()"},
		{"the caller forwards T to the callee", "return innerK<K, T>(v);"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// TestSiblingConstraintOpenShapesPinned pins two Known issues beside the closing of a named generic constraint over
// another type parameter (`[K any, T into[K]]`, recorded per instantiation as `GoImplement<Name, into<nint>>`). A
// sibling nested inside another type (`T into[[]K]`) is not closed, so `nested(Many{2}, []int{1})` writes no record
// for `where T : into<slice<K>>` (CS0315 expected). A POINTER type argument under a sibling constraint
// (`ptr(&Box{7}, 1)`, with `(*Box).Into`) gets neither a record nor the proxy a self-referential constraint gets, so
// the call passes `ж<Box>` against `where T : into<K>` (CS0311 expected). A cure for either adds a record or changes
// the call, and turns this pin. docs/KnownIssues.md, "A constraint with a method and a type term does not compile",
// names both shapes; the behavioral guard for the closed shapes is GenericConstraintRecord.
func TestSiblingConstraintOpenShapesPinned(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/siblingopen\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type into[K any] interface {
	Into(K) K
}

type Many []int

func (m Many) Into(k []int) []int { return append(k, m...) }

func nested[K any, T into[[]K]](v T, k []K) []K { return v.Into(k) }

type Box struct{ n int }

func (b *Box) Into(k int) int { return b.n + k }

func ptr[K any, T into[K]](v T, k K) K { return v.Into(k) }

func main() {
	fmt.Println(nested(Many{2}, []int{1}))
	fmt.Println(ptr(&Box{7}, 1))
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

	dir := filepath.Join(options.go2csPath, "src", "example.com", "siblingopen")
	main := readGenerated(t, filepath.Join(dir, "main.cs"))
	info := readGenerated(t, filepath.Join(dir, "package_info.cs"))

	for _, arm := range []struct {
		name, want string
	}{
		{"the nested sibling constrains T over a slice of K", "where T : into<slice<K>>"},
		{"the nested sibling call infers both arguments", "nested(new Many(new nint[]{2}.slice()), slice<nint>([1]))"},
		{"the pointer argument is passed bare against the sibling constraint", "ptr<nint, ж<Box>>(Ꮡ(new Box(7)), 1)"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	for _, arm := range []struct {
		name, absent string
	}{
		{"the nested sibling is not closed", "GoImplement<Many"},
		{"the pointer argument gets no record", "GoImplement<Box"},
	} {
		if strings.Contains(info, arm.absent) {
			t.Errorf("%s: found %s", arm.name, arm.absent)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s\npackage_info.cs:\n%s", main, info)
	}
}
