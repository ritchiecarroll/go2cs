// arrayDimsCompanion_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// Which generics gain an array-dims companion (arrayDimsCompanion.go), and which exported call is
// refused. One axis per function: each control differs from `zero` in exactly one of the three
// conditions (a zero-value sink, an array instantiation, unexported).
const arrayDimsCompanionFixture = `package dims

// zero builds a zero T and is instantiated with an array: it carries a companion.
func zero[T any]() T { var x T; return x }

// boxed builds its zero through new(T), the other sink.
func boxed[T any]() *T { return new(T) }

// forward has no sink of its own; it forwards T to zero, so the fixpoint gives it a companion.
func forward[T any]() T { return zero[T]() }

// noArray builds a zero T but no instantiation passes an array: no companion.
func noArray[T any]() T { var x T; return x }

// noSink is instantiated with an array but builds no zero: no companion.
func noSink[T any](v T) T { return v }

// Exported builds a zero T and is instantiated with an array; its C# arity is seen by other
// assemblies, so the call is refused instead.
func Exported[T any]() T { var x T; return x }

func use() {
	_ = zero[[4]byte]()
	_ = boxed[[2][3]int32]()
	_ = forward[[8]uint16]()
	_ = noArray[int]()
	_ = noSink([3]int{})
	_ = Exported[[5]byte]()
	_ = Exported[int]()
}
`

func loadArrayDimsFixture(t *testing.T) (*Visitor, *packages.Package) {
	t.Helper()

	return loadArrayDimsFixtureSource(t, arrayDimsCompanionFixture)
}

func loadArrayDimsFixtureSource(t *testing.T, source string) (*Visitor, *packages.Package) {
	t.Helper()

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":  "module example/dims\n\ngo 1.23\n",
		"dims.go": source,
	})

	production := loadProductionForDir(t, dir)

	// The facts read the declaring package through descriptorCarrierPackage, as the descriptor
	// companion does (see descriptorCompanionCall_test.go), so the fixture installs it.
	previousSource := currentPackageSource

	t.Cleanup(func() {
		currentPackageSource = previousSource
		arrayDimsFactsCacheLock.Lock()
		arrayDimsFactsKey, arrayDimsFactsValue = nil, nil
		arrayDimsFactsCacheLock.Unlock()
	})

	currentPackageSource = production

	return &Visitor{info: production.TypesInfo, pkg: production.Types}, production
}

func TestArrayDimsCompanionSelectsOnlyCarryingGenerics(t *testing.T) {
	visitor, production := loadArrayDimsFixture(t)

	want := map[string][]int{
		"zero":     {0},
		"boxed":    {0},
		"forward":  {0},
		"noArray":  nil,
		"noSink":   nil,
		"Exported": nil,
	}

	for name, indices := range want {
		fn, _ := production.Types.Scope().Lookup(name).(*types.Func)

		if fn == nil {
			t.Fatalf("fixture has no function %s", name)
		}

		if got := visitor.arrayDimsCompanionParams(fn); !slices.Equal(got, indices) {
			t.Errorf("%s: companion indices = %v, want %v", name, got, indices)
		}
	}

	// Each dims type is declared once, by the function that owns it.
	owned := map[string]string{}
	facts := arrayDimsFactsFor(production, visitor.arrayDimsInputs())

	for fn, dimsList := range facts.ownedTypes {
		for _, cargo := range dimsList {
			name := cargo.typeName()

			if previous, seen := owned[name]; seen {
				t.Errorf("%s declared by both %s and %s", name, previous, fn.Name())
			}

			owned[name] = fn.Name()
		}
	}

	for _, name := range []string{"ᴀ4", "ᴀ2_3", "ᴀ8"} {
		if _, declared := owned[name]; !declared {
			t.Errorf("no function declares %s (declared: %v)", name, owned)
		}
	}

	if _, declared := owned["ᴀ5"]; declared {
		t.Errorf("ᴀ5 belongs to the refused exported call and must not be declared")
	}
}

// Package main is never imported, so an exported generic there has no outside caller to fix its C#
// arity: it carries the companion as an unexported one does, and nothing is refused. A read of a map
// whose element type is the type parameter is a zero sink (a miss answers the zero); a store is not.
const arrayDimsMainFixture = `package main

func Exported[T any]() T { var x T; return x }

func mapRead[K comparable, V any](m map[K]V, k K) V { return m[k] }

func mapCommaOk[K comparable, V any](m map[K]V, k K) (V, bool) { v, ok := m[k]; return v, ok }

func mapStore[K comparable, V any](m map[K]V, k K, v V) { m[k] = v }

func main() {
	_ = Exported[[5]byte]()
	m := map[int][3]int{}
	_ = mapRead(m, 1)
	_, _ = mapCommaOk(m, 1)
	mapStore(m, 1, [3]int{})
}
`

func TestArrayDimsPackageMainExportedAndMapReads(t *testing.T) {
	visitor, production := loadArrayDimsFixtureSource(t, arrayDimsMainFixture)

	want := map[string][]int{
		"Exported":   {0},
		"mapRead":    {1},
		"mapCommaOk": {1},
		"mapStore":   nil,
	}

	for name, indices := range want {
		fn, _ := production.Types.Scope().Lookup(name).(*types.Func)

		if fn == nil {
			t.Fatalf("fixture has no function %s", name)
		}

		if got := visitor.arrayDimsCompanionParams(fn); !slices.Equal(got, indices) {
			t.Errorf("%s: companion indices = %v, want %v", name, got, indices)
		}
	}

	for _, file := range production.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			if callExpr, isCall := node.(*ast.CallExpr); isCall {
				if funIdent := getCallFunIdent(callExpr.Fun); funIdent != nil {
					if instance, ok := production.TypesInfo.Instances[funIdent]; ok {
						if refusal := visitor.arrayDimsRefusal(funIdent, instance.TypeArgs); refusal != "" {
							t.Errorf("%s refused in package main: %q", funIdent.Name, refusal)
						}
					}
				}
			}

			return true
		})
	}
}

func TestArrayDimsRefusesOnlyTheExportedArrayCall(t *testing.T) {
	visitor, production := loadArrayDimsFixture(t)

	refused := map[string]bool{}

	for _, file := range production.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			callExpr, isCall := node.(*ast.CallExpr)

			if !isCall {
				return true
			}

			funIdent := getCallFunIdent(callExpr.Fun)

			if funIdent == nil {
				return true
			}

			instance, ok := production.TypesInfo.Instances[funIdent]

			if !ok {
				return true
			}

			key := funIdent.Name + "[" + instance.TypeArgs.At(0).String() + "]"

			if refusal := visitor.arrayDimsRefusal(funIdent, instance.TypeArgs); refusal != "" {
				refused[key] = true

				if !strings.Contains(refusal, "Exported") || !strings.Contains(refusal, "[5]byte") {
					t.Errorf("%s: refusal does not name the function and the type argument: %q", key, refusal)
				}
			}

			return true
		})
	}

	if !refused["Exported[[5]byte]"] {
		t.Errorf("Exported[[5]byte] was not refused (refused: %v)", refused)
	}

	if len(refused) != 1 {
		t.Errorf("exactly one call should be refused, got %v", refused)
	}
}

func TestArrayDimsCompanionArgSpellsDimsAndForwards(t *testing.T) {
	visitor, _ := loadArrayDimsFixture(t)

	byteType := types.Typ[types.Byte]

	if got := visitor.arrayDimsCompanionArg(types.NewArray(byteType, 16), false); got != "ᴀ16" {
		t.Errorf("[16]byte: %q, want ᴀ16", got)
	}

	if got := visitor.arrayDimsCompanionArg(types.NewArray(types.NewArray(byteType, 3), 2), false); got != "ᴀ2_3" {
		t.Errorf("[2][3]byte: %q, want ᴀ2_3", got)
	}

	if got := visitor.arrayDimsCompanionArg(byteType, true); got != arrayDimsNoneType {
		t.Errorf("byte: %q, want %s", got, arrayDimsNoneType)
	}

	typeParam := types.NewTypeParam(types.NewTypeName(0, nil, "T", nil), types.NewInterfaceType(nil, nil))
	visitor.currentFuncArrayDimsNames = map[*types.TypeParam]string{typeParam: "Tᴀ"}

	if got := visitor.arrayDimsCompanionArg(typeParam, true); got != "Tᴀ" {
		t.Errorf("forwarded T: %q, want Tᴀ", got)
	}
}

// The array-dims OVERLOAD (DESIGN-array-type-argument-length.md 3.3 and 3.5): an exported generic that
// reaches a TYPE-ONLY sink, here another package's function that published a record, gains an
// additive arity-2 form, and only a call site with dims to pass supplies the companion.
const arrayDimsOverloadDep = `package dep

// Sink stands for abi.TypeFor[T](): its package published a GoArrayDimsCompanion record for it.
func Sink[T any]() int { return 0 }
`

const arrayDimsOverloadFixture = `package dims

import "example/dims/dep"

// Reach is exported and reaches the sink: it gains the overload whether or not a caller here needs it.
func Reach[T any](v T) int { return dep.Sink[T]() }

// Zero is exported and builds a zero value: it keeps its refusal (COORD ruling 2026-11-25).
func Zero[T any]() T { var x T; return x }

// reach is unexported, forwards to the sink and is instantiated with an array: an ordinary companion.
func reach[T any]() int { return dep.Sink[T]() }

func use() {
	_ = Reach([2]string{})
	_ = Reach(1)
	_ = dep.Sink[[3]int]()
	_ = dep.Sink[int]()
	_ = reach[[4]byte]()
}
`

func loadArrayDimsOverloadFixture(t *testing.T, records map[string][]int) (*Visitor, *packages.Package) {
	t.Helper()

	return loadArrayDimsOverloadFixtureSource(t, arrayDimsOverloadFixture, records)
}

func loadArrayDimsOverloadFixtureSource(t *testing.T, source string, records map[string][]int) (*Visitor, *packages.Package) {
	t.Helper()

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/dims\n\ngo 1.23\n",
		"dims.go":    source,
		"dep/dep.go": arrayDimsOverloadDep,
	})

	production := loadProductionForDir(t, dir)
	previousSource := currentPackageSource

	t.Cleanup(func() {
		currentPackageSource = previousSource
		arrayDimsFactsCacheLock.Lock()
		arrayDimsFactsKey, arrayDimsFactsValue = nil, nil
		arrayDimsFactsCacheLock.Unlock()
		resetArrayDimsRecords()
	})

	currentPackageSource = production

	// The dependency's metadata, as importPackageInfoLines would read it: a record, or none at all.
	resetArrayDimsRecords()
	arrayDimsRecordsLock.Lock()
	importedArrayDimsCompanions["example/dims/dep"] = records
	arrayDimsRecordsLock.Unlock()

	return &Visitor{info: production.TypesInfo, pkg: production.Types}, production
}

// arrayDimsCallSupplies answers each instantiated call's companion supply, keyed `Name[typeArg]`.
func arrayDimsCallSupplies(visitor *Visitor, production *packages.Package) map[string]string {
	supplies := map[string]string{}

	for _, file := range production.Syntax {
		ast.Inspect(file, func(node ast.Node) bool {
			callExpr, isCall := node.(*ast.CallExpr)

			if !isCall {
				return true
			}

			funIdent := getCallFunIdent(callExpr.Fun)

			if funIdent == nil {
				return true
			}

			instance, ok := production.TypesInfo.Instances[funIdent]

			if !ok {
				return true
			}

			fn, _ := production.TypesInfo.Uses[funIdent].(*types.Func)
			supplies[funIdent.Name+"["+instance.TypeArgs.At(0).String()+"]"] = strings.Join(visitor.arrayDimsCompanionSupply(fn, instance.TypeArgs), ",")

			return true
		})
	}

	return supplies
}

func TestArrayDimsOverloadForAnExportedSinkReachingGeneric(t *testing.T) {
	visitor, production := loadArrayDimsOverloadFixture(t, map[string][]int{"Sink": {0}})

	lookup := func(name string) *types.Func {
		fn, _ := production.Types.Scope().Lookup(name).(*types.Func)

		if fn == nil {
			t.Fatalf("fixture has no function %s", name)
		}

		return fn
	}

	for name, want := range map[string]struct {
		indices    []int
		overloaded bool
	}{
		"Reach": {[]int{0}, true},
		"Zero":  {nil, false},
		"reach": {[]int{0}, false},
	} {
		fn := lookup(name)

		if got := visitor.arrayDimsCompanionParams(fn); !slices.Equal(got, want.indices) {
			t.Errorf("%s: companion indices = %v, want %v", name, got, want.indices)
		}

		if got := visitor.arrayDimsCompanionOverloaded(fn); got != want.overloaded {
			t.Errorf("%s: overloaded = %v, want %v", name, got, want.overloaded)
		}
	}

	// An array call site supplies the phantom; a non-array call site of an overload keeps arity 1; an
	// unexported carrier's every call site supplies.
	want := map[string]string{
		"Reach[[2]string]": "ᴀ2",
		"Reach[int]":       "",
		"Sink[[3]int]":     "ᴀ3",
		"Sink[int]":        "",
		"reach[[4]byte]":   "ᴀ4",
	}

	got := arrayDimsCallSupplies(visitor, production)

	for key, supply := range want {
		if got[key] != supply {
			t.Errorf("%s: supply %q, want %q", key, got[key], supply)
		}
	}

	// The overload's call sites declare their dims in the CALLER (use); the unexported carrier owns its own.
	facts := arrayDimsFactsFor(production, visitor.arrayDimsInputs())
	owners := map[string]string{}

	for fn, dimsList := range facts.ownedTypes {
		for _, cargo := range dimsList {
			owners[cargo.typeName()] = fn.Name()
		}
	}

	if !maps.Equal(owners, map[string]string{"ᴀ2": "use", "ᴀ3": "use", "ᴀ4": "reach"}) {
		t.Errorf("phantom owners = %v", owners)
	}
}

// A sink that reads the TYPE of its argument, reflect.TypeFor[T]() or the typed nil `(*T)(nil)`, needs every length the
// type holds, not an array's own alone: the phantom states the element chain's and the first map key's as well. `kept`
// builds a zero value and no more, so a slice of arrays gives it nothing; `plain` is never given a length.
const arrayDimsTypeForFixture = `package dims

import "reflect"

func local[T any]() reflect.Type { return reflect.TypeFor[T]() }

func older[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }

func forward[T any]() reflect.Type { return older[T]() }

func plain[T any]() reflect.Type { return reflect.TypeFor[T]() }

func kept[T any]() T { var v T; return v }

func use() {
	_ = local[[3]int]()
	_ = local[[][3]int]()
	_ = local[map[[16]byte]bool]()
	_ = forward[map[[2]int][][3]string]()
	_ = forward[[2][][3]int]()
	_ = plain[[]int]()
	_ = kept[[][5]int]()
	_ = reflect.TypeFor[[6]int]()
	defer reflect.TypeFor[[7]int]()
}
`

func TestArrayDimsTypeForSinksTakeEveryLength(t *testing.T) {
	visitor, production := loadArrayDimsFixtureSource(t, arrayDimsTypeForFixture)
	scope := production.Types.Scope()

	for name, want := range map[string][]int{"local": {0}, "older": {0}, "forward": {0}, "plain": nil, "kept": nil} {
		if got := visitor.arrayDimsCompanionParams(scope.Lookup(name).(*types.Func)); !slices.Equal(got, want) {
			t.Errorf("%s: companion indices = %v, want %v", name, got, want)
		}
	}

	declarations := map[string]string{}

	for _, owned := range arrayDimsFactsFor(production, visitor.arrayDimsInputs()).ownedTypes {
		for _, cargo := range owned {
			declarations[cargo.typeName()] = cargo.declaration()
		}
	}

	// ᴀ7 is there for the deferred call; the direct call at [6]int is written as Go's own body and needs none.
	want := map[string]string{
		"ᴀ3":     "private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }",
		"ᴀe3":    "private sealed class ᴀe3 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; }",
		"ᴀk16":   "private sealed class ᴀk16 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] KeyDims { get; } = [16]; }",
		"ᴀe3k2":  "private sealed class ᴀe3k2 : IGoArrayDims { public static nint[] Dims { get; } = []; public static nint[] ChainDims { get; } = [3]; public static nint[] KeyDims { get; } = [2]; }",
		"ᴀ2e2_3": "private sealed class ᴀ2e2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2]; public static nint[] ChainDims { get; } = [2, 3]; }",
		"ᴀ7":     "private sealed class ᴀ7 : IGoArrayDims { public static nint[] Dims { get; } = [7]; }",
	}

	if !maps.Equal(declarations, want) {
		t.Errorf("phantoms = %v\nwant %v", declarations, want)
	}
}

func TestArrayDimsOverloadNeedsTheRecord(t *testing.T) {
	visitor, production := loadArrayDimsOverloadFixture(t, map[string][]int{})

	for key, supply := range arrayDimsCallSupplies(visitor, production) {
		if key == "reach[[4]byte]" {
			continue
		}

		if supply != "" {
			t.Errorf("%s: supplies %q with no record to read", key, supply)
		}
	}

	if fn, _ := production.Types.Scope().Lookup("Reach").(*types.Func); visitor.arrayDimsCompanionOverloaded(fn) {
		t.Errorf("Reach gained an overload with no record for the sink it reaches")
	}
}

func TestArrayDimsOverloadForwarderLine(t *testing.T) {
	typeParam := types.NewTypeParam(types.NewTypeName(0, nil, "T", nil), types.NewInterfaceType(nil, nil))
	visitor := &Visitor{currentFuncArrayDimsNames: map[*types.TypeParam]string{typeParam: "Tᴀ"}}

	got := visitor.arrayDimsOverloadForwarder("public", false, "Handle<T>", "Make", "<T, Tᴀ>", "T value", "\r\n    where Tᴀ : IGoArrayDims")

	if want := "public static Handle<T> Make<T>(T value) => Make<T, ᴀnone>(value);"; got != want {
		t.Errorf("forwarder\n got %s\nwant %s", got, want)
	}

	got = visitor.arrayDimsOverloadForwarder("public", false, "ref T", "At", "<T, K, Tᴀ>", "ref T x, K k", "\r\n    where K : new()\r\n    where Tᴀ : IGoArrayDims")

	if want := "public static ref T At<T, K>(ref T x, K k) where K : new() => ref At<T, K, ᴀnone>(ref x, k);"; got != want {
		t.Errorf("ref forwarder\n got %s\nwant %s", got, want)
	}
}

// TestArrayDimsFactsMeasureATargetScope pins the target the facts hand the hand-own registry. A function
// registered for one os/arch target (internal/cpu's osInit is registered for darwin/arm64 alone) is read by
// the facts' displaced test, and goosScope.includes refuses a bare GOOS against such an entry by panicking.
// The facts passed goosOfTarget(...) until the darwin/arm64 merge, so every target's conversion of
// internal/cpu failed on cpu.go (GO2CS2008) and dropped its records from package_info.cs.
func TestArrayDimsFactsMeasureATargetScope(t *testing.T) {
	visitor, production := loadArrayDimsFixture(t)

	previous, had := manualConversionFuncs["example/dims"]
	manualConversionFuncs["example/dims"] = map[string]goosScope{"noSink": {"darwin/arm64"}}

	t.Cleanup(func() {
		if had {
			manualConversionFuncs["example/dims"] = previous
		} else {
			delete(manualConversionFuncs, "example/dims")
		}
	})

	var noSink *ast.FuncDecl

	for _, file := range production.Syntax {
		for _, decl := range file.Decls {
			if funcDecl, ok := decl.(*ast.FuncDecl); ok && funcDecl.Name.Name == "noSink" {
				noSink = funcDecl
			}
		}
	}

	if noSink == nil {
		t.Fatal("fixture has no noSink declaration")
	}

	for _, target := range []string{"windows/amd64", "darwin/amd64", "darwin/arm64"} {
		visitor.options.targetPlatform = target
		inputs := visitor.arrayDimsInputs()

		if inputs.target != target {
			t.Errorf("%s: the facts read target %q, want the full os/arch target", target, inputs.target)
		}

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: the facts panicked over a target-scoped registration: %v", target, r)
				}
			}()

			computeArrayDimsFacts(production, inputs)

			// The answer, not only the absence of a panic: the facts' displaced test asks the registry with
			// inputs.target, and noSink is displaced at darwin/arm64 and at no other target. The facts' own
			// outputs cannot show it for this fixture, since an unexported displaced generic keeps its companion
			// analysis, so the registry call is read directly; TestTargetScopedRegistrationConvertsEndToEnd reads
			// the displacement in a whole conversion's emission. It sits inside the recover, so a regressed
			// target fails this test and not the whole test binary.
			if got, want := isManualFuncDeclInPackage(production.Types.Path(), inputs.target, noSink), target == "darwin/arm64"; got != want {
				t.Errorf("%s: noSink displaced = %v, want %v", target, got, want)
			}
		}()
	}
}

// THE ORDER THAT PICKS A PHANTOM'S OWNER (G, 2026-12-14). Each dims phantom is declared once per side, beside
// the first owner in source order, and three sorts decide which is first: the carriers by declaration, the
// overload calls by position, and the emitted functions (the owner of a call outside every function). Each sort
// compared Position.String() spellings, which is lexical: "dims.go:11:1" sorted before "dims.go:4:1", and the
// phantom was declared beside the LATER function. Each fixture puts its two candidate owners across a digit
// boundary, and the assertion reads the emitted declaration itself.

// arrayDimsOwnerOrderCarriers: two carriers own the same `ᴀ4`; first is declared on line 4, second on line 11.
const arrayDimsOwnerOrderCarriers = `package dims

// first is the carrier declared first: the one that owns ᴀ4.
func first[T any]() T { var x T; return x }

//
//
//
//
// second is declared on line 11, a two-digit line, so its spelling sorts first as text.
func second[T any]() T { var x T; return x }

func use() {
	_ = second[[4]int]()
	_ = first[[4]int]()
}
`

// arrayDimsOwnerOrderCalls: two calls of a recorded sink pass `[3]int`, on line 6 (in early) and line 12 (in late).
const arrayDimsOwnerOrderCalls = `package dims

import "example/dims/dep"

// early encloses the first call: the function that owns ᴀ3.
func early() int { return dep.Sink[[3]int]() }

//
//
//
// late's call is on line 12.
func late() int { return dep.Sink[[3]int]() }
`

// arrayDimsOwnerOrderOutside: a call outside every function, whose owner is the first emitted function (line 7,
// not line 12).
const arrayDimsOwnerOrderOutside = `package dims

import "example/dims/dep"

var _ = dep.Sink[[3]int]()

func a() {}

//
//
// b is declared on line 12.
func b() {}
`

func TestArrayDimsPhantomOwnerIsTheFirstInSourceOrder(t *testing.T) {
	for _, c := range []struct {
		name, source, phantom, owner, other string
		recorded                            bool // the fixture calls dep.Sink, whose record makes it an overload call
	}{
		{"carriers, by declaration", arrayDimsOwnerOrderCarriers, "ᴀ4", "first", "second", false},
		{"overload calls, by position", arrayDimsOwnerOrderCalls, "ᴀ3", "early", "late", true},
		{"a call outside every function: the first emitted function", arrayDimsOwnerOrderOutside, "ᴀ3", "a", "b", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var visitor *Visitor
			var production *packages.Package

			if c.recorded {
				visitor, production = loadArrayDimsOverloadFixtureSource(t, c.source, map[string][]int{"Sink": {0}})
			} else {
				visitor, production = loadArrayDimsFixtureSource(t, c.source)
			}

			lookup := func(name string) *types.Func {
				fn, _ := production.Types.Scope().Lookup(name).(*types.Func)

				if fn == nil {
					t.Fatalf("fixture has no function %s", name)
				}

				return fn
			}

			owner, other := lookup(c.owner), lookup(c.other)

			// The fixture must straddle a digit boundary, or it proves nothing: its two owners' spellings sort the other
			// way round as text.
			ownerAt, otherAt := production.Fset.Position(owner.Pos()), production.Fset.Position(other.Pos())

			if !(ownerAt.Line < otherAt.Line && otherAt.String() < ownerAt.String()) {
				t.Fatalf("fixture does not straddle a digit boundary: %s, %s", ownerAt, otherAt)
			}

			declaration := "private sealed class " + c.phantom + " : IGoArrayDims"

			if got := visitor.arrayDimsTypeDeclarations(owner); !strings.Contains(got, declaration) {
				t.Errorf("%s (line %d) does not declare %s; got %q", c.owner, ownerAt.Line, c.phantom, got)
			}

			if got := visitor.arrayDimsTypeDeclarations(other); got != "" {
				t.Errorf("%s (line %d) declares %q; the phantom belongs beside %s, first in source order",
					c.other, otherAt.Line, got, c.owner)
			}
		})
	}
}

// TestElementsTakeTheArrayDimsCompanion guards elementSinkTypeParams: an unexported generic that builds its type
// parameter's zero as an element takes the companion and hands it to the element factory; one whose elements are all
// written, one no array reaches, and a method do not.
func TestElementsTakeTheArrayDimsCompanion(t *testing.T) {
	mainCs := convertTypeParamArrayProbe(t, "elementdims", `package main

func made[V any](n int) []V        { return make([]V, n) }
func varArray[V any]() [2]V        { var a [2]V; return a }
func shortLit[V any](one V) [3]V   { return [3]V{one} }
func keyedLit[V any](one V) []V    { return []V{2: one} }
func nested[V any]() [][2]V        { return make([][2]V, 1) }
func full[V any](one V) [2]V       { return [2]V{one, one} }
func plain[V any](n int) []V       { return make([]V, n) }
func miss[V any]() [2]V            { m := map[string][2]V{}; return m["x"] }
func stored[V any](one [2]V)       { m := map[string][2]V{}; m["x"] = one }

func local[V any]() (V, int) {
	var z V
	var s struct{ a [2]V }
	return z, len(s.a)
}

type table[V any] struct{ n int }

func (t *table[V]) rows() []V { return make([]V, t.n) }

func main() {
	one := [3]int{1}
	_ = made[[3]int](2)
	_ = varArray[[3]int]()
	_ = shortLit(one)
	_ = keyedLit(one)
	_ = nested[[3]int]()
	_ = full(one)
	_ = plain[int](2)
	_ = miss[[3]int]()
	stored([2][3]int{})
	_, _ = local[[3]int]()
	_ = (&table[[3]int]{n: 2}).rows()
}
`)

	for _, want := range []string{
		"new slice<V>(n, () => GoArrayZero.Of<V, Vᴀ>())",
		"array<V> a = new(2, () => GoArrayZero.Of<V, Vᴀ>());",
		".array(3, () => GoArrayZero.Of<V, Vᴀ>())",
		"new slice<array<V>>(1, () => new(2, () => GoArrayZero.Of<V, Vᴀ>()))",
		"made<array<nint>, ᴀ3>(2)",
		"full<V>(V one)",
		"plain<V>(nint n) { return new slice<V>(n); }",
		"miss<array<nint>, ᴀ3>()",
		"stored<V>(",
		"local<array<nint>, ᴀ3>()",
		"internal array<V> a = new(2);", // the struct is declared outside local, where Vᴀ does not exist
		"rows<V>(this ref table<V> t) { return new slice<V>(t.n); }",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %s", want)
		}
	}

	if t.Failed() {
		t.Log(mainCs)
	}
}

const arrayDimsReadValueFixture = `package dims

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func value[T any](v T) reflect.Type { return reflect.TypeOf(v) }

func address[T any](v T) reflect.Type { return reflect.ValueOf(&v).Type() }

func over[T any](v T) bool { return reflect.TypeOf([]T{v}) == reflect.TypeFor[map[string]*T]() }

func through[T any]() reflect.Type { return value[[]T](nil) }

func boxed[T any](v T) any { return v }

func printed[T any](v T) { fmt.Println(v) }

func Failed[E error](err E) reflect.Type { return reflect.TypeOf(&err) }

func Printed[T any](v T) { fmt.Println(v) }

func Decoded[T any](doc []byte) (v T) { json.Unmarshal(doc, &v); return v }

func keyed[T comparable]() reflect.Type { return reflect.TypeFor[map[T]int]() }

func arrayOf[T any]() reflect.Type { return reflect.TypeFor[[4]T]() }

func use() {
	value[[][3]int](nil)
	address[[][3]int](nil)
	over[[][3]int](nil)
	through[[3]int]()
	boxed[[][3]int](nil)
	printed[[][3]int](nil)
	keyed[[3]int]()
	arrayOf[[3]int]()
}
`

// TestArrayDimsValueSinks: a function that reads the type of a value of T, of its address or of a type built over T takes
// T's companion. An exported one that only prints a value does not, and neither does one that asks for map[T]int or [4]T,
// whose lengths a companion of T cannot state in full.
func TestArrayDimsValueSinks(t *testing.T) {
	visitor, production := loadArrayDimsFixtureSource(t, arrayDimsReadValueFixture)
	scope := production.Types.Scope()

	for name, want := range map[string][]int{
		"value": {0}, "address": {0}, "over": {0}, "through": {0}, "boxed": {0}, "printed": {0}, "Decoded": {0},
		"Printed": nil, "keyed": nil, "arrayOf": nil, "Failed": nil,
	} {
		if got := visitor.arrayDimsCompanionParams(scope.Lookup(name).(*types.Func)); !slices.Equal(got, want) {
			t.Errorf("%s: companion indices = %v, want %v", name, got, want)
		}
	}

	over := scope.Lookup("over").(*types.Func)
	typeParam := over.Type().(*types.Signature).TypeParams().At(0)
	visitor.currentFuncArrayDimsNames, visitor.currentFuncTypeReadNames = visitor.collectArrayDimsCompanions(over)

	str, slice := types.Typ[types.String], types.NewSlice(typeParam)

	for _, c := range []struct {
		t    types.Type
		want string
	}{
		{typeParam, "Tᴀ"},
		{slice, "golib.ᴀelem<Tᴀ>"},
		{types.NewPointer(slice), "golib.ᴀelem<Tᴀ>"},
		{types.NewChan(types.SendRecv, typeParam), "golib.ᴀelem<Tᴀ>"},
		{types.NewMap(str, typeParam), "golib.ᴀvalue<Tᴀ>"},
		{types.NewSlice(types.NewMap(str, slice)), "golib.ᴀvalue<Tᴀ>"},
		{types.NewMap(typeParam, str), arrayDimsNoneType},
		{types.NewArray(typeParam, 4), "ᴀ4"},
		{str, arrayDimsNoneType},
	} {
		if got := visitor.arrayDimsCompanionArg(c.t, true); got != c.want {
			t.Errorf("companion of %s = %s, want %s", c.t, got, c.want)
		}
	}
}
