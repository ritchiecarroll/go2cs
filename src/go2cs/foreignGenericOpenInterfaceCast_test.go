// foreignGenericOpenInterfaceCast_test.go - Gbtc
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
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

// TestForeignGenericOpenInterfaceCastRecordsDefinitions pins the converter's decision for another package's generic
// type converted, inside a generic function, to a generic interface over the type's own parameters
// (foreignGenericInterfaceAdapterIsOpen). Such a pair is recorded in the importer by both DEFINITIONS and the cast
// names the generic adapter go2cs-gen mints there, instantiated at the site's own arguments: by value, by pointer, for
// a witness carrier (whose witness parameter is counted on both sides) and for an interface that takes a later
// parameter (InterfaceArguments). Before the cure the value cast named the closed adapter of another instantiation
// (CS1503) and the pointer cast recorded the instantiation itself, the function's type parameter in an assembly
// attribute (CS0246). An interface argument that is a composite of the function's parameter (`Getter[[]T]`) takes the
// same route (TestForeignGenericOpenInterfaceCastCompositeArguments). The declining arms keep their routes: a PROMOTED
// method and the closed casts, whose records stay closed.
func TestForeignGenericOpenInterfaceCastRecordsDefinitions(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/opencast\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "cache", "cache.go"), `package cache

type Object interface{ GetName() string }

type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return i.Obj.GetName() }

type Handler[T Object] interface {
	OnAdd(obj T)
	Wrap(obj T) Item[T]
}

type HandlerFuncs[T Object] struct{ AddFunc func(obj T) }

func (r HandlerFuncs[T]) OnAdd(obj T)        { r.AddFunc(obj) }
func (r HandlerFuncs[T]) Wrap(obj T) Item[T] { return Item[T]{Obj: obj} }

type Embedded[T Object] struct{ HandlerFuncs[T] }

type Informer[T Object] struct{ handlers []Handler[T] }

func (s *Informer[T]) Add(handler Handler[T]) { s.handlers = append(s.handlers, handler) }
`)
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Getter[T any] interface{ Get() T }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Valuer[V any] interface{ Value() V }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Value() V { return p.Val }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"example.com/opencast/cache"
	"example.com/opencast/lib"
)

type pod struct{ name string }

func (p *pod) GetName() string { return p.name }

func register[T cache.Object](inf *cache.Informer[T]) {
	inf.Add(cache.HandlerFuncs[T]{AddFunc: func(obj T) { println(obj.GetName()) }})
	inf.Add(&cache.HandlerFuncs[T]{AddFunc: func(obj T) { println(obj.GetName()) }})
	inf.Add(cache.Embedded[T]{})
}

func wrap[T any](v T) lib.Getter[T] { return &lib.Box[T]{V: v} }

func values[K comparable, V any](k K, v V) lib.Valuer[V] { return lib.Pair[K, V]{Key: k, Val: v} }

func slices[T any](v T) lib.Getter[[]T] { return lib.Box[[]T]{V: []T{v}} }

func main() {
	inf := &cache.Informer[*pod]{}
	inf.Add(cache.HandlerFuncs[*pod]{AddFunc: func(obj *pod) { println(obj.GetName()) }})
	register(inf)
	println(wrap(1).Get(), values("k", true).Value(), len(slices(2).Get()))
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "opencast")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	const cachePkg, libPkg = "go.example.com.opencast.cache_package.", "go.example.com.opencast.lib_package."

	// The open pairs: one definition record each, and a cast naming the generic adapter at the site's arguments.
	for _, want := range []string{
		"[assembly: GoImplement(typeof(" + cachePkg + "HandlerFuncs<,>), typeof(" + cachePkg + "Handler<,>))]",
		"[assembly: GoImplement(typeof(" + cachePkg + "HandlerFuncs<,>), typeof(" + cachePkg + "Handler<,>), Pointer = true)]",
		"[assembly: GoImplement(typeof(" + libPkg + "Box<>), typeof(" + libPkg + "Getter<>), Pointer = true)]",
		"[assembly: GoImplement(typeof(" + libPkg + "Pair<,>), typeof(" + libPkg + "Valuer<>), InterfaceArguments = new[] { 1 })]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing the open record\n  %s\n%s", want, info)
		}
	}

	for _, want := range []string{
		"new cache_HandlerFuncsᴠHandler<T, TΔObject>(new cache.HandlerFuncs<T, TΔObject>(",
		"new cache_HandlerFuncsжHandler<T, TΔObject>(Ꮡ(new cache.HandlerFuncs<T, TΔObject>(",
		"new lib_BoxжGetter<T>(Ꮡ(new lib.Box<T>(",
		"new lib_PairᴠValuer<K, V>(new lib.Pair<K, V>(",
		"new lib_BoxᴠGetter<slice<T>>(new lib.Box<slice<T>>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the open cast\n  %s\n%s", want, mainCS)
		}
	}

	// No record carries the function's type parameter in an assembly attribute any more (the pointer arm's old record).
	if strings.Contains(info, "HandlerFuncs<T, TΔObject>") {
		t.Errorf("package_info.cs records an instantiation at the function's type parameters\n%s", info)
	}

	// The declining arm: a promoted method takes no open record.
	for _, unwanted := range []string{"typeof(" + cachePkg + "Embedded<,>)"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs records a declined pair as open\n  %s\n%s", unwanted, info)
		}
	}

	// The control: the closed cast keeps its closed record, witness argument included (the L4d cure).
	if want := "GoImplement<" + cachePkg + "HandlerFuncs<ж<pod>, " + cachePkg + "ObjectΔshapeDyn<ж<pod>>>, "; !strings.Contains(info, want) {
		t.Errorf("package_info.cs is missing the closed record\n  %s\n%s", want, info)
	}
}

// TestForeignClosedInstantiationsShareTheOpenAdapter guards the F2 cure (the issue was docs/KnownIssues.md, "Two
// conversions of another package's generic type to its generic interface, at different type arguments, do not build").
// Two CLOSED conversions of one foreign generic, each to its own instantiation of a GENERIC interface (Box[int] as
// Getter[int], Box[string] as Getter[string]), once took one closed record each, and both casts named one adapter,
// lib_BoxжGetter by pointer and lib_BoxᴠGetter by value, which go2cs-gen then minted twice (CS0102, CS0111, CS0579, and
// CS8646 by value). A closed site now takes the open route: one record of both definitions per receiver form, and each
// cast names the generic adapter at its own closed arguments. An argument-dependent pair (Box[int] as a non-generic
// interface whose method returns int) keeps its closed record, since only the closed arguments satisfy it.
func TestForeignClosedInstantiationsShareTheOpenAdapter(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/closedpair\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Getter[T any] interface{ Get() T }

type IntGetter interface{ Get() int }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Aggregation interface{ privateAggregation() }

type Hist[N int64 | float64] struct{ Count N }

func (Hist[N]) privateAggregation() {}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/closedpair/lib"

func main() {
	var a lib.Getter[int] = &lib.Box[int]{V: 3}
	var b lib.Getter[string] = &lib.Box[string]{V: "one"}
	var c lib.Getter[int] = lib.Box[int]{V: 1}
	var d lib.Getter[string] = lib.Box[string]{V: "q"}
	var e lib.IntGetter = lib.Box[int]{V: 2}
	var f lib.Aggregation = lib.Hist[int64]{Count: 3}
	var g lib.Aggregation = lib.Hist[float64]{Count: 2.5}
	println(a.Get(), b.Get(), c.Get(), d.Get(), e.Get(), f != nil, g != nil)
}

func collect[N int64 | float64](dest *lib.Aggregation, n N) {
	*dest = lib.Hist[N]{Count: n}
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "closedpair")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	const libPkg = "go.example.com.closedpair.lib_package."

	for _, want := range []string{
		"[assembly: GoImplement(typeof(" + libPkg + "Box<>), typeof(" + libPkg + "Getter<>))]",
		"[assembly: GoImplement(typeof(" + libPkg + "Box<>), typeof(" + libPkg + "Getter<>), Pointer = true)]",
		// The struct-value arm to a NON-generic interface (otel's metricdata Histogram as Aggregation).
		"[assembly: GoImplement(typeof(" + libPkg + "Hist<>), typeof(" + libPkg + "Aggregation))]",
		// The control: the argument-dependent pair keeps its closed record.
		"[assembly: GoImplement<" + libPkg + "Box<nint>, " + libPkg + "IntGetter>]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing the record\n  %s\n%s", want, info)
		}
	}

	for _, unwanted := range []string{"Box<nint>, " + libPkg + "Getter<nint>>", "Box<@string>, " + libPkg + "Getter<@string>>", "GoImplement<" + libPkg + "Hist<"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs still records a closed instantiation of the open pair\n  %s\n%s", unwanted, info)
		}
	}

	for _, want := range []string{
		"new lib_BoxжGetter<nint>(Ꮡ(new lib.Box<nint>(",
		"new lib_BoxжGetter<@string>(Ꮡ(new lib.Box<@string>(",
		"new lib_BoxᴠGetter<nint>(new lib.Box<nint>(",
		"new lib_BoxᴠGetter<@string>(new lib.Box<@string>(",
		"new lib_BoxᴠIntGetter(new lib.Box<nint>(",
		"new lib_HistᴠAggregation<int64>(new lib.Hist<int64>(",
		"new lib_HistᴠAggregation<float64>(new lib.Hist<float64>(",
		"new lib_HistᴠAggregation<N>(new lib.Hist<N>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the cast\n  %s\n%s", want, mainCS)
		}
	}
}

// TestForeignClosedInstantiationsTakeTheOpenAdapterThroughPromotion pins the closed-site open route when a method the
// interface requires is PROMOTED from an embedded interface field: google.golang.org/grpc's GenericClientStream embeds
// ClientStream, so BidiStreamingClient's CloseSend reaches the struct through the embed. go2cs-gen's adapter forwards
// a promoted member through the box's value (`m_box.Value.CloseSend()`) on the open route exactly as on the closed
// one, so the promotion does not tie the adapter to one instantiation, and two closed instantiations of the pair
// composed one closed class twice. The value twin is a non-generic interface whose only method is promoted.
func TestForeignClosedInstantiationsTakeTheOpenAdapterThroughPromotion(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/promotedpair\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Closer interface{ Close() string }

type Duplex[Req, Res any] interface {
	Send(Req)
	Recv() Res
	Closer
}

type Tail[Res any] interface {
	Recv() Res
	Closer
}

type Pipe[Req, Res any] struct {
	Closer
	next Res
}

func (p *Pipe[Req, Res]) Send(r Req) {}

func (p *Pipe[Req, Res]) Recv() Res { return p.next }

type Named interface{ Name() string }

type Labeled[N int64 | float64] struct {
	Named
	V N
}
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/promotedpair/lib"

type shut struct{}

func (shut) Close() string { return "closed" }

func (shut) Name() string { return "named" }

func main() {
	var a lib.Duplex[int, string] = &lib.Pipe[int, string]{Closer: shut{}}
	var b lib.Duplex[bool, int] = &lib.Pipe[bool, int]{Closer: shut{}}
	var c lib.Tail[string] = &lib.Pipe[int, string]{Closer: shut{}}
	var d lib.Named = lib.Labeled[int64]{Named: shut{}}
	var e lib.Named = lib.Labeled[float64]{Named: shut{}}
	println(a.Close(), b.Close(), c.Close(), d.Name(), e.Name())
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "promotedpair")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	const libPkg = "go.example.com.promotedpair.lib_package."

	for _, want := range []string{
		"[assembly: GoImplement(typeof(" + libPkg + "Pipe<,>), typeof(" + libPkg + "Duplex<,>), Pointer = true)]",
		"[assembly: GoImplement(typeof(" + libPkg + "Pipe<,>), typeof(" + libPkg + "Tail<>), Pointer = true, InterfaceArguments = new[] { 1 })]",
		"[assembly: GoImplement(typeof(" + libPkg + "Labeled<>), typeof(" + libPkg + "Named))]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing the record\n  %s\n%s", want, info)
		}
	}

	for _, unwanted := range []string{"GoImplement<" + libPkg + "Pipe<", "GoImplement<" + libPkg + "Labeled<"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs still records a closed instantiation of the open pair\n  %s\n%s", unwanted, info)
		}
	}

	for _, want := range []string{
		"new lib_PipeжDuplex<nint, @string>(",
		"new lib_PipeжDuplex<bool, nint>(",
		"new lib_PipeжTail<nint, @string>(",
		"new lib_LabeledᴠNamed<int64>(",
		"new lib_LabeledᴠNamed<float64>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the cast\n  %s\n%s", want, mainCS)
		}
	}
}

// TestForeignClosedInstantiationsKeptOnTheClosedRoute pins the closed conversions the F2 cure leaves on the closed
// route, each of which still collides when two instantiations meet (docs/KnownIssues.md, "Two closed conversions of
// another package's generic type that keep their own adapter do not build"). Each pair records two closed
// instantiations and both casts name one non-generic adapter, which go2cs-gen then declares twice (CS0102, CS0111,
// CS0579, CS8646): an argument-dependent pair (Entry[string, int] and Entry[string, bool] as Keyed, `Key() K` against
// `Key() string`), an interface instantiated with the type's argument (Fixed[int] as Conv[int, int], Fixed[string] as
// Conv[string, int]), a method promoted from an embedded STRUCT by value, by pointer, through an embedded pointer and
// at depth 2, and a shape-witness carrier by value (Funcs[*pod] and Funcs[*svc] as Agg, whose Count calls T's ID). A
// fifth class fails differently: an interface whose type parameter no method names (Same[int, int] as Tagged[int]
// beside Same[string, bool] as Tagged[bool]) takes the open cast, but the two sites map the parameter to different
// positions, the record is dropped as a conflict, and the open adapter is never minted (CS0246). The
// carrier is held by the value gate's shapeWitnessArity condition (interfaceConversion.go): its C# definition carries
// a witness parameter the instantiation's Go arguments do not name, so the open adapter would be spelled with one type
// argument against two. A cure of any class changes its casts and turns this test red.
func TestForeignClosedInstantiationsKeptOnTheClosedRoute(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/keptclosed\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Keyed interface{ Key() string }

type Entry[K comparable, V any] struct {
	K K
	V V
}

func (e Entry[K, V]) Key() K { return e.K }

type Conv[T, R any] interface{ Do(T) R }

type Fixed[T any] struct{ N int }

func (f Fixed[T]) Do(T) int { return f.N }

type Named interface{ Name() string }

type Inner struct{ S string }

func (i Inner) Name() string { return i.S }

type Wrap[T any] struct {
	Inner
	V T
}

type PtrWrap[T any] struct {
	*Inner
	V T
}

type Mid[T any] struct{ Wrap[T] }

type Agent interface{ ID() string }

type Agg interface{ Count() int }

type Funcs[T Agent] struct{ Items []T }

func (f Funcs[T]) Count() int {
	n := 0
	for _, it := range f.Items {
		if it.ID() != "" {
			n++
		}
	}
	return n
}

type Tagged[T any] interface{ Tag() string }

type Same[A, B any] struct{}

func (Same[A, B]) Tag() string { return "same" }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/keptclosed/lib"

type pod struct{}

func (*pod) ID() string { return "pod" }

type svc struct{}

func (*svc) ID() string { return "svc" }

func main() {
	var a1 lib.Keyed = lib.Entry[string, int]{K: "a1"}
	var a2 lib.Keyed = lib.Entry[string, bool]{K: "a2"}
	var b1 lib.Conv[int, int] = lib.Fixed[int]{N: 1}
	var b2 lib.Conv[string, int] = lib.Fixed[string]{N: 2}
	var c1 lib.Named = lib.Wrap[int]{Inner: lib.Inner{S: "c1"}}
	var c2 lib.Named = lib.Wrap[string]{Inner: lib.Inner{S: "c2"}}
	var c3 lib.Named = &lib.Wrap[int]{Inner: lib.Inner{S: "c3"}}
	var c4 lib.Named = &lib.Wrap[string]{Inner: lib.Inner{S: "c4"}}
	var c5 lib.Named = lib.PtrWrap[int]{Inner: &lib.Inner{S: "c5"}}
	var c6 lib.Named = lib.PtrWrap[string]{Inner: &lib.Inner{S: "c6"}}
	var c7 lib.Named = lib.Mid[int]{Wrap: lib.Wrap[int]{Inner: lib.Inner{S: "c7"}}}
	var c8 lib.Named = lib.Mid[string]{Wrap: lib.Wrap[string]{Inner: lib.Inner{S: "c8"}}}
	var d1 lib.Agg = lib.Funcs[*pod]{Items: []*pod{{}}}
	var d2 lib.Agg = lib.Funcs[*svc]{}
	var e1 lib.Tagged[int] = lib.Same[int, int]{}
	var e2 lib.Tagged[bool] = lib.Same[string, bool]{}
	println(a1.Key(), a2.Key(), b1.Do(0), b2.Do(""), c1.Name(), c2.Name(), c3.Name(), c4.Name())
	println(c5.Name(), c6.Name(), c7.Name(), c8.Name(), d1.Count(), d2.Count(), e1.Tag(), e2.Tag())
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "keptclosed")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	const libPkg = "go.example.com.keptclosed.lib_package."

	for _, want := range []string{
		"[assembly: GoImplement<" + libPkg + "Entry<@string, nint>, " + libPkg + "Keyed>]",
		"[assembly: GoImplement<" + libPkg + "Entry<@string, bool>, " + libPkg + "Keyed>]",
		"[assembly: GoImplement<" + libPkg + "Fixed<nint>, " + libPkg + "Conv<nint, nint>>]",
		"[assembly: GoImplement<" + libPkg + "Fixed<@string>, " + libPkg + "Conv<@string, nint>>]",
		"[assembly: GoImplement<" + libPkg + "Wrap<nint>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "Wrap<@string>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "Wrap<nint>, " + libPkg + "Named>(Pointer = true)]",
		"[assembly: GoImplement<" + libPkg + "Wrap<@string>, " + libPkg + "Named>(Pointer = true)]",
		"[assembly: GoImplement<" + libPkg + "PtrWrap<nint>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "PtrWrap<@string>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "Mid<nint>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "Mid<@string>, " + libPkg + "Named>]",
		"[assembly: GoImplement<" + libPkg + "Funcs<ж<pod>, " + libPkg + "AgentΔshapeDyn<ж<pod>>>, " + libPkg + "Agg>]",
		"[assembly: GoImplement<" + libPkg + "Funcs<ж<svc>, " + libPkg + "AgentΔshapeDyn<ж<svc>>>, " + libPkg + "Agg>]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing the closed record\n  %s\n%s", want, info)
		}
	}

	for _, unwanted := range []string{"typeof(" + libPkg + "Funcs<>)", "typeof(" + libPkg + "Funcs<,>)"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs records the witness carrier by its definition\n  %s\n%s", unwanted, info)
		}
	}

	// The phantom interface parameter: the casts name the open adapter, but the two sites fill Tagged's T from
	// different positions of Same (either one at Same[int, int], only B at Same[string, bool]), so the record is
	// dropped as a conflict and go2cs-gen never mints lib_SameᴠTagged (CS0246).
	if strings.Contains(info, libPkg+"Same<") {
		t.Errorf("package_info.cs records the phantom-parameter pair\n%s", info)
	}

	for _, want := range []string{
		"new lib_EntryᴠKeyed(new lib.Entry<@string, nint>(",
		"new lib_EntryᴠKeyed(new lib.Entry<@string, bool>(",
		"new lib_FixedᴠConv(new lib.Fixed<nint>(",
		"new lib_FixedᴠConv(new lib.Fixed<@string>(",
		"new lib_WrapᴠNamed(new lib.Wrap<nint>(",
		"new lib_WrapᴠNamed(new lib.Wrap<@string>(",
		"new lib_WrapжNamed(Ꮡ(new lib.Wrap<nint>(",
		"new lib_WrapжNamed(Ꮡ(new lib.Wrap<@string>(",
		"new lib_PtrWrapᴠNamed(new lib.PtrWrap<nint>(",
		"new lib_PtrWrapᴠNamed(new lib.PtrWrap<@string>(",
		"new lib_MidᴠNamed(new lib.Mid<nint>(",
		"new lib_MidᴠNamed(new lib.Mid<@string>(",
		"new lib_FuncsᴠAgg(new lib.Funcs<ж<pod>, lib.AgentΔshapeDyn<ж<pod>>>(",
		"new lib_FuncsᴠAgg(new lib.Funcs<ж<svc>, lib.AgentΔshapeDyn<ж<svc>>>(",
		"new lib_SameᴠTagged<nint, nint>(new lib.Same<nint, nint>(",
		"new lib_SameᴠTagged<@string, bool>(new lib.Same<@string, bool>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the closed cast\n  %s\n%s", want, mainCS)
		}
	}
}

// TestForeignGenericOpenInterfaceCastCompositeArguments pins the open route for another package's generic type whose
// type argument is a COMPOSITE of the function's type parameter (foreignGenericInterfaceRecordName): Box[[]U] as
// Getter[[]U] by value and &Box[map[string]U] as Getter[map[string]U] by pointer are recorded by both definitions, and
// each cast names the generic adapter at the site's own arguments, nested ones included, which also pins the rendered
// target name foreignOpenInterfaceAdapterArguments cuts its list from. Before the cure both took the closed route: a
// record of the instantiation, the function's U in an assembly attribute (CS0246), and a cast naming the closed adapter
// (CS1503). Pair[U, U] as Valuer[U] has two identical arguments, and the definitions choose the second
// (InterfaceArguments), the parameter Value returns. &Box[func() U] as Getter[func() U] takes the same route: a parameter
// inside a func type once read as no parameter at all, and the cast recorded Box<Func<U>>.
func TestForeignGenericOpenInterfaceCastCompositeArguments(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/compositearg\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), `package lib

type Getter[T any] interface{ Get() T }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

type Valuer[V any] interface{ Value() V }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Value() V { return p.Val }
`)
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "example.com/compositearg/lib"

func nested[U any](x U) lib.Getter[[]U] { return lib.Box[[]U]{V: []U{x}} }

func keyed[U any](x U) lib.Getter[map[string]U] { return &lib.Box[map[string]U]{V: map[string]U{"k": x}} }

func same[U comparable](u U) lib.Valuer[U] { return lib.Pair[U, U]{Key: u, Val: u} }

func deferred[U any](u U) lib.Getter[func() U] { return &lib.Box[func() U]{V: func() U { return u }} }

func main() {
	println(len(nested(1).Get()), len(keyed("s").Get()), same(2).Value(), deferred(3).Get()())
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

	appOut := filepath.Join(options.go2csPath, "src", "example.com", "compositearg")
	mainCS := readGenerated(t, filepath.Join(appOut, "main.cs"))
	info := readGenerated(t, filepath.Join(appOut, PackageInfoFileName))

	const libPkg = "go.example.com.compositearg.lib_package."

	for _, want := range []string{
		"[assembly: GoImplement(typeof(" + libPkg + "Box<>), typeof(" + libPkg + "Getter<>))]",
		"[assembly: GoImplement(typeof(" + libPkg + "Box<>), typeof(" + libPkg + "Getter<>), Pointer = true)]",
		"[assembly: GoImplement(typeof(" + libPkg + "Pair<,>), typeof(" + libPkg + "Valuer<>), InterfaceArguments = new[] { 1 })]",
	} {
		if !strings.Contains(info, want) {
			t.Errorf("package_info.cs is missing the open record\n  %s\n%s", want, info)
		}
	}

	for _, want := range []string{
		"new lib_BoxᴠGetter<slice<U>>(new lib.Box<slice<U>>(",
		"new lib_BoxжGetter<map<@string, U>>(Ꮡ(new lib.Box<map<@string, U>>(",
		"new lib_PairᴠValuer<U, U>(new lib.Pair<U, U>(",
		"new lib_BoxжGetter<Func<U>>(Ꮡ(new lib.Box<Func<U>>(",
	} {
		if !strings.Contains(mainCS, want) {
			t.Errorf("main.cs is missing the open cast\n  %s\n%s", want, mainCS)
		}
	}

	// No record carries the function's type parameter in an assembly attribute (the closed route's old records).
	for _, unwanted := range []string{"Box<slice<U>>", "Box<map<@string, U>>", "Pair<U, U>", "Func<U>"} {
		if strings.Contains(info, unwanted) {
			t.Errorf("package_info.cs records an instantiation at the function's type parameter\n  %s\n%s", unwanted, info)
		}
	}
}

// TestForeignInterfaceCastDoesNotReenterThePackageLock is a NON-generic foreign struct converted to an interface its
// package does not adapt it to (`var x named = &lib.S{}`), where that package declares a witnessed generic function
// that instantiates another package's generic one. The cast's branch records the pair under packageLock, and the
// foreign open route's two names (foreignGenericInterfaceRecordName, openGenericImplementRecordName) were read inside
// it: each asks shapeWitnessArity, whose first foreign load of lib computes lib's witness selection, which reaches
// genericFuncSource for gen.Count, which takes packageLock again. sync.Mutex is not re-entrant, so the conversion
// hung for good ("all goroutines are asleep" from the CLI; crypto/ecdsa's elliptic.CurveParams to Curve, crypto/tls
// and crypto/x509 under hosted tests-cnr). The names are now read before the lock, and only on the open route.
// Both drivers reach the branch: the production conversion of the package and its -tests conversion, whose test
// file makes the same kind of cast. A hung arm panics with every goroutine's stack rather than wait for go test's
// own deadline.
func TestForeignInterfaceCastDoesNotReenterThePackageLock(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads the fixture module via go/packages")
	}

	for _, tests := range []bool{false, true} {
		name := "production"

		if tests {
			name = "-tests"
		}

		t.Run(name, func(t *testing.T) {
			isolateConverterPathGlobals(t)

			root := t.TempDir()
			moduleDir := filepath.Join(root, "lockreentry")

			writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.com/lockreentry\n\ngo 1.23\n")
			writeModuleFile(t, filepath.Join(moduleDir, "gen", "gen.go"), `package gen

type Namer interface{ Name() string }

func Count[T Namer](items []T) int {
	n := 0
	for _, item := range items {
		n += len(item.Name())
	}
	return n
}
`)
			writeModuleFile(t, filepath.Join(moduleDir, "lib", "lib.go"), `package lib

import "example.com/lockreentry/gen"

type Namer interface{ Name() string }

func Total[T Namer](items []T) int { return gen.Count(items) }

type S struct{ N string }

func (s *S) Name() string { return s.N }
`)
			writeModuleFile(t, filepath.Join(moduleDir, "app", "app.go"), `package app

import "example.com/lockreentry/lib"

type named interface{ Name() string }

func First() string {
	var x named = &lib.S{N: "abc"}
	return x.Name()
}
`)
			writeModuleFile(t, filepath.Join(moduleDir, "app", "app_test.go"), `package app

import (
	"testing"

	"example.com/lockreentry/lib"
)

type labeled interface{ Name() string }

func TestFirst(t *testing.T) {
	var x labeled = &lib.S{N: "abcd"}

	if First() != "abc" || x.Name() != "abcd" || lib.Total([]*lib.S{{N: "ab"}}) != 2 {
		t.Fatal("names")
	}
}
`)

			goRoot := build.Default.GOROOT

			if goRoot == "" {
				goRoot = runtime.GOROOT()
			}

			options := Options{
				goRoot:              goRoot,
				goPath:              build.Default.GOPATH,
				go2csPath:           filepath.Join(root, "runtime"),
				targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
				indentSpaces:        4,
				preferVarDecl:       true,
				useChannelOperators: true,
				convertTests:        tests,
				testAction:          "convert",
			}

			build.Default.GOROOT = options.goRoot
			build.Default.GOPATH = options.goPath

			outDir := filepath.Join(root, "out")
			done := make(chan error, 1)

			go func() { done <- processConversion(filepath.Join(moduleDir, "app"), true, outDir, options) }()

			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("%s conversion: %v", name, err)
				}
			case <-time.After(2 * time.Minute):
				debug.SetTraceback("all")
				panic("the " + name + " conversion of a foreign pointer-to-interface cast did not finish in 2 minutes: " +
					"a name read under packageLock re-entered it (see the goroutine holding it below)")
			}

			appCS := readGenerated(t, filepath.Join(outDir, "app.cs"))

			if want := "new lib_Sжnamed("; !strings.Contains(appCS, want) {
				t.Errorf("app.cs is missing the local adapter cast %q:\n%s", want, appCS)
			}

			if tests {
				testCS := readGenerated(t, filepath.Join(outDir, "app_test.cs"))

				if want := "lib_Sжlabeled(Ꮡ(new lib.S("; !strings.Contains(testCS, want) {
					t.Errorf("app_test.cs is missing the local adapter cast %q:\n%s", want, testCS)
				}
			}
		})
	}
}
