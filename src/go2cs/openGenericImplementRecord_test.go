// openGenericImplementRecord_test.go - Gbtc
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

// A conversion made at a generic type's OWN type parameters (`return &it` inside `NewIter[T]`, where it is a
// `sliceIter[T]`) names the generic adapter `sliceIterжIter<T>` at the cast site, but no record could carry it:
// an attribute's type argument cannot name the enclosing method's T, so the record was suppressed. The adapter
// then existed only when some OTHER cast closed the same pair (`sliceIter[int]` in main); a type reached ONLY
// through its parameters (counter[T] below) emitted CS0246 at the cast. The pair is now recorded by its
// DEFINITION, `[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter), Pointer = true)]`, which an unbound
// generic can spell, and the value form likewise.
//
// A FOREIGN generic whose required methods do not mention its type parameters (lib.Box[T] as Iter: Next() bool) is
// recorded by its definition too, package-qualified, since C33 (foreignGenericAdapterIsOpen): go2cs-gen emits one
// generic adapter `lib_BoxжIter<T>` for it. Before C33 its pointer path recorded the CLOSED
// `GoImplement<…lib_package.Box<T>, Iter>`, which names T out of scope; that record must be gone.
//
// An interface over the type's OWN parameters (holder[T] as Getter[T]) is recorded by both definitions,
// `GoImplement(typeof(holder<>), typeof(Getter<>), Pointer = true)`, which go2cs-gen rebuilds as
// `holderжGetter<T> : Getter<T>`; before that record the cast site named an adapter no record produced (CS0246).
// Control: the closed sliceIter[int] record is unchanged and sits beside the open one.

func TestOpenGenericImplementIsRecordedByDefinition(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/opengeneric\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Box[T any] struct{ V T }

func (b *Box[T]) Next() bool { return false }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"

	"example.com/opengeneric/lib"
)

type Iter interface{ Next() bool }

type Namer interface{ Name() string }

type Getter[T any] interface{ Get() T }

type sliceIter[T any] []T

func (s *sliceIter[T]) Next() bool { return len(*s) > 0 }

type counter[T any] struct{ n T }

func (c *counter[T]) Next() bool { return false }

type pair[K comparable, V any] struct {
	k K
	v V
}

func (p pair[K, V]) Name() string { return fmt.Sprint(p.k) }

type holder[T any] struct{ v T }

func (h *holder[T]) Get() T { return h.v }

func NewIter[T any](values []T) Iter {
	it := sliceIter[T](values)
	return &it
}

func NewCounter[T any]() Iter { return &counter[T]{} }

func asNamer[K comparable, V any](p pair[K, V]) Namer { return p }

func foreign[T any]() Iter { return &lib.Box[T]{} }

func overT[T any]() Getter[T] { return &holder[T]{} }

func main() {
	closed := sliceIter[int]{1}
	var i Iter = &closed
	fmt.Println(i.Next(), NewIter([]string{"a"}).Next(), NewCounter[int]().Next(),
		asNamer(pair[int, bool]{1, true}).Name(), foreign[int]().Next(), overT[int]().Get())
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

	info := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "opengeneric", PackageInfoFileName))

	for _, want := range []string{
		"[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter), Pointer = true)]",
		"[assembly: GoImplement(typeof(counter<>), typeof(Iter), Pointer = true)]",
		"[assembly: GoImplement(typeof(pair<,>), typeof(Namer))]",
		"[assembly: GoImplement<sliceIter<nint>, Iter>(Pointer = true)]", // control: the closed record is unchanged
		"[assembly: GoImplement(typeof(go.example.com.opengeneric.lib_package.Box<>), typeof(Iter), Pointer = true)]",
		"[assembly: GoImplement(typeof(holder<>), typeof(Getter<>), Pointer = true)]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	// Control: the foreign generic's closed record, which named T out of scope, is no longer written.
	for _, unwanted := range []string{"lib_package.Box<T>"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs records an out-of-scope definition (%s)", unwanted)
		}
	}

	if t.Failed() {
		t.Logf("package_info.cs:\n%s", info)
	}
}

// An EMBEDDED interface gives a generic struct the same two record forms (visitStructType.go's promoted-pair arms),
// and the bare name `gv` named no type there either (CS0305). gv satisfies worker by VALUE through the embed alone, so
// its promotion is recorded by its definition. An interface over the struct's OWN type parameters (src[T]) can be
// named by no open record (`typeof(src<T>)` leaves T unbound), so neither form is written for it, while the
// forwarders still are: gxa promotes next() and gxb promotes reset(), and gy, whose value satisfies src[T], takes value
// forwarders for both. gxb is reachable only through the
// self-instantiation, since go/types reads *gxb as not implementing src[T] over the bare definition.
func TestEmbeddedInterfaceOfGenericIsRecordedByDefinition(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/embedgeneric\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type worker interface{ name() string }

type impl struct{}

func (impl) name() string { return "impl" }

type gv[T any] struct {
	worker
	v T
}

type src[T any] interface {
	next() T
	reset()
}

type gxa[T any] struct{ src[T] }

func (g *gxa[T]) reset() {}

type gxb[T any] struct{ src[T] }

func (g *gxb[T]) next() T { var z T; return z }

type gy[T any] struct{ src[T] }

type ints struct{ i int }

func (s *ints) next() int { return s.i }

func (s *ints) reset() {}

func main() {
	var w worker = gv[int]{worker: impl{}}
	var a src[int] = &gxa[int]{src: &ints{}}
	var b src[int] = &gxb[int]{src: &ints{}}
	var c src[int] = gy[int]{src: &ints{}}
	fmt.Println(w.name(), a.next(), b.next(), c.next())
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

	var convertErr error

	stderr := captureStderr(t, func() { convertErr = NewModuleConverter(options).ConvertModule(appDir) })

	if convertErr != nil {
		t.Fatalf("ConvertModule: %v", convertErr)
	}

	// No pair is warned: gxa and gxb build through go2cs-gen's re-open of a pointer record's interface, and gy (its value
	// satisfies src[T] through the embed alone) through the value forwarders below, which the re-open validates.
	for _, quiet := range []string{"gxa embeds", "gxb embeds", "gy embeds"} {
		if strings.Contains(stderr, quiet) {
			t.Errorf("a pair that builds is warned (%s); stderr:\n%s", quiet, stderr)
		}
	}

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "embedgeneric")
	info := readGenerated(t, filepath.Join(outDir, PackageInfoFileName))
	source := readGenerated(t, filepath.Join(outDir, "main.cs"))

	if want := "[assembly: GoImplement(typeof(gv<>), typeof(worker), Promoted = true)]"; !strings.Contains(info, want) {
		t.Errorf("package_info.cs is missing %s", want)
	}

	for _, unwanted := range []string{"GoImplement<gv, worker>", "typeof(src<T>)", "typeof(gxa<>)", "typeof(gxb<>)", "typeof(gy<>)"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs records a pair no open record can name (%s)", unwanted)
		}
	}

	for _, want := range []string{"next<T>(this gxa<T> recvᴛ) => recvᴛ.src.next()", "reset<T>(this gxb<T> recvᴛ) => recvᴛ.src.reset()",
		"next<T>(this gy<T> recvᴛ) => recvᴛ.src.next()", "reset<T>(this gy<T> recvᴛ) => recvᴛ.src.reset()"} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing the promoted forwarder %s", want)
		}
	}

	if t.Failed() {
		t.Logf("package_info.cs:\n%s\nmain.cs:\n%s", info, source)
	}
}

// A LOCAL generic named func type converted to a generic interface over its OWN type parameters, in order, is
// recorded with both sides by definition: `GoImplement(typeof(valueFunc<>), typeof(Value<>))`, which go2cs-gen
// rebuilds as `valueFuncᴠValue<T> : Value<T>`. The interface-over-T rule above withheld the record, so a pair no cast
// instantiated (pairFunc) had no adapter, and the cast site composed the interface's argument list into the class
// name, `valueFuncᴠValue<T><T>` (CS1526, k8s.io/kube-openapi's pkg/cached). An interface parameter that no method names
// (the second of Pair) is a parameter of the adapter, `swapFuncᴠPair<K, E, T> : Pair<E, T>`. A mapping that no position can
// name (listFunc[T] as Value[[]T]) spells the interface with golib's placeholder for T.
func TestGenericFuncTypeOverOwnParamsIsRecordedByDefinition(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/genericfunc\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Value[T any] interface{ Get() T }

type Pair[K, E any] interface{ Key() K }

type valueFunc[T any] func() T

func (f valueFunc[T]) Get() T { return f() }

type pairFunc[K, E any] func() (K, E)

func (f pairFunc[K, E]) Key() K { k, _ := f(); return k }

type listFunc[T any] func() []T

func (f listFunc[T]) Get() []T { return f() }

type swapFunc[K, E any] func() (E, K)

func (f swapFunc[K, E]) Key() E { e, _ := f(); return e }

func Func[T any](fn func() T) Value[T] { return valueFunc[T](fn) }

func MakePair[K, E any](fn func() (K, E)) Pair[K, E] { return pairFunc[K, E](fn) }

func List[T any](fn func() []T) Value[[]T] { return listFunc[T](fn) }

func Swap[K, E any](fn func() (E, K)) Pair[E, K] { return swapFunc[K, E](fn) }

func main() {
	fmt.Println(Func(func() int { return 1 }).Get(), MakePair(func() (string, int) { return "k", 2 }).Key(),
		len(List(func() []int { return nil }).Get()), Swap(func() (bool, int) { return true, 3 }).Key())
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

	outDir := filepath.Join(options.go2csPath, "src", "example.com", "genericfunc")
	info := readGenerated(t, filepath.Join(outDir, PackageInfoFileName))
	source := readGenerated(t, filepath.Join(outDir, "main.cs"))

	for _, want := range []string{
		"[assembly: GoImplement(typeof(valueFunc<>), typeof(Value<>))]",
		// No method of Pair names its E: the adapter is generic over it, after the type's own two (parameterizedInterfaceAdapter.go).
		"[assembly: GoImplement(typeof(pairFunc<,>), typeof(Pair<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(go.golib.GoTypeParameter2) })]",
		"[assembly: GoImplement(typeof(swapFunc<,>), typeof(Pair<,>), InterfaceTypeArguments = new[] { typeof(go.golib.GoTypeParameter1), typeof(go.golib.GoTypeParameter2) })]",
		"[assembly: GoImplement(typeof(listFunc<>), typeof(Value<slice<go.golib.GoTypeParameter0>>))]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing %s", want)
		}
	}

	for _, want := range []string{"new valueFuncᴠValue<T>(", "new pairFuncᴠPair<K, E, E>(", "new swapFuncᴠPair<K, E, K>(", "new listFuncᴠValue<T>("} {
		if !strings.Contains(source, want) {
			t.Errorf("main.cs is missing %s", want)
		}
	}

	for _, unwanted := range []string{"ᴠValue<T><", "ᴠPair<K, E><"} {
		if strings.Contains(source, unwanted) {
			t.Errorf("main.cs composes an argument list into an adapter name (%s)", unwanted)
		}
	}

	if t.Failed() {
		t.Logf("package_info.cs:\n%s\nmain.cs:\n%s", info, source)
	}
}

// TestOpenPointerImplementLinesAreParsed pins the loader of importedOpenPointerImplements: every OPEN generic pointer
// record form the converter writes is read, with the interface's type arguments dropped, and a record that proves
// nothing about the declaring package's own type (a qualified struct, a value record, a closed record) is not.
func TestOpenPointerImplementLinesAreParsed(t *testing.T) {
	lines := []string{
		"[assembly: GoImplement(typeof(box<>), typeof(Getter), Pointer = true)]",
		"[assembly: GoImplement(typeof(typedResourceEventHandler<,>), typeof(ResourceEventHandler), Pointer = true)]",
		"[assembly: GoImplement(typeof(delayingType<>), typeof(TypedDelayingInterface<>), Pointer = true)]",
		"[assembly: GoImplement(typeof(listMerger<,>), typeof(Value<>), Pointer = true, InterfaceArguments = new[] { 1 })]",
		"  [assembly: GoImplement(typeof(gw<>), typeof(go.io_package.Reader), Pointer = true)]  ",
		// Not this package's own type: a local adapter for a FOREIGN generic.
		"[assembly: GoImplement(typeof(go.example.test.arity.gp_package.Box<>), typeof(Getter), Pointer = true)]",
		// Not pointer records, or not open.
		"[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter))]",
		"[assembly: GoImplement<box<nint>, Getter>(Pointer = true)]",
	}

	want := [][2]string{
		{"box", "Getter"},
		{"typedResourceEventHandler", "ResourceEventHandler"},
		{"delayingType", "TypedDelayingInterface"},
		{"listMerger", "Value"},
		{"gw", "go.io_package.Reader"},
	}

	got := parseExportedOpenPointerImplementLines(lines)

	if len(got) != len(want) {
		t.Fatalf("parsed %d pairs, want %d: %v", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("pair %d = %v, want %v", i, got[i], want[i])
		}
	}
}
