// foreignUnexportedPromotionRefusal_test.go - Gbtc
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
	"slices"
	"strings"
	"testing"
)

// A library that seals its interfaces with unexported methods, and the types another package embeds to meet them.
const foreignUnexportedLib = `package lib

type I interface {
	m() string
	Name() string
}

type T struct{}

func (T) m() string    { return "lib.m" }
func (T) Name() string { return "T" }

func CallM(i I) string { return i.m() }

// Sentinel is the crypto/internal/fips140/drbg.DefaultReader shape: an interface whose only method is unexported.
type Sentinel interface{ sentinel() }

type mark struct{}

func (mark) sentinel() {}

var Mark Sentinel = mark{}

func IsMarked(x any) bool { _, ok := x.(Sentinel); return ok }

// Sealed is the generated-gRPC shape: an interface sealed by a void unexported marker that an exported struct supplies.
type Sealed interface {
	Hello() string
	mustEmbedSealed()
}

type UnimplementedSealed struct{}

func (UnimplementedSealed) Hello() string  { return "unimplemented" }
func (UnimplementedSealed) mustEmbedSealed() {}

func Greet(s Sealed) string { return s.Hello() }

// Acting supplies a marker that does something.
type Acting struct{}

func (Acting) Hello() string    { return "acting" }
func (Acting) mustEmbedSealed() { println("marked") }

// Wrap meets I only through its unexported interface field, which another package cannot reach; Outer meets it through an
// unexported struct field.
type hidden interface {
	m() string
	Name() string
}

type Wrap struct{ hidden }

func NewWrap() Wrap { return Wrap{T{}} }

// Half has Name by pointer alone, so a value of it does not meet hidden.
type Half struct{ hidden }

func (*Half) Name() string { return "Half" }

type inner struct{}

func (inner) m() string { return "inner.m" }

type Outer struct{ inner }

func (Outer) Name() string { return "Outer" }

// Deep meets I through an interface below an unexported struct field, and has it itself in C#.
type deep struct{ I }
type Deep struct{ deep }

// Of's v names its type parameter and its n does not.
type Of[E any] struct{ V E }

func (o Of[E]) v() E   { return o.V }
func (o *Of[E]) n() int { return 1 }

type Valuer[E any] interface{ v() E }
type Counter interface{ n() int }

// Fn meets I with a method of its own, on a type whose pair with I this package leaves to its importers, as it leaves
// every pair with the unexported anyM.
type Fn func() string

func (f Fn) m() string  { return f() }
func (Fn) Name() string { return "Fn" }

// Over has m through a struct that has no name, so no type of lib's can forward it.
type Open = struct{ inner }
type Over struct{ Open }

type anyM interface{ m() string }

func Any(i anyM) string { return i.m() }

// F binds its type argument's m through the constraint.
func F[X I](x X) string { return x.m() }

// Put's constraint has a void method, which names its type argument.
type Putter[E any] interface{ put(E) }

func (o *Of[E]) put(e E) { o.V = e }

func Put[E any, X Putter[E]](x X, e E) { x.put(e) }

// PutZero reads its type parameter's zero value, so it takes a shape witness.
func PutZero[E any, X Putter[E]](x X, e E) bool { var z X; x.put(e); return any(z) == nil }

// Mark's void method names none.
type Marker interface{ mark() }

type Marks struct{ N int }

func (m *Marks) mark() { m.N++ }

func Marked[X Marker](x X) X { x.mark(); return x }
func MarkedZero[X Marker](x X) bool { var z X; x.mark(); return any(z) == nil }

// Kept and KeptPut are generic types whose methods call the void methods.
type Kept[X Marker] struct{ V X }

func (k Kept[X]) Do() { k.V.mark() }

type KeptPut[E any, X Putter[E]] struct{ V X }

func (k KeptPut[E, X]) Do(e E) { k.V.put(e) }
`

const foreignUnexportedMain = `package main

import (
	"fmt"

	"example/fup/lib"
)

type J interface {
	lib.I
	m() string
}

type U struct{ lib.Half }

func (*U) m() string { return "main.m" }

func main() {
	var j J = &U{}
	fmt.Println(j.Name(), j.m(), lib.CallM(j))
}
`

func writeForeignUnexportedModule(t *testing.T, mainSource string) string {
	t.Helper()

	dir := t.TempDir()

	writeModuleFiles(t, dir, map[string]string{
		"go.mod":     "module example/fup\n\ngo 1.24\n",
		"lib/lib.go": foreignUnexportedLib,
		"main.go":    mainSource,
	})

	return dir
}

// TestForeignUnexportedPromotionRefusedThroughTheCommandLine: a conversion whose method lies behind another
// package's unexported field is refused by name, at the conversion, and the run exits non-zero.
func TestForeignUnexportedPromotionRefusedThroughTheCommandLine(t *testing.T) {
	dir := writeForeignUnexportedModule(t, foreignUnexportedMain)

	stderr, err := runConverterOnFixture(t, dir, "CGO_ENABLED=0")

	if err == nil {
		t.Fatalf("U meets lib.I's m only through the unexported interface field hidden of lib.Half; the conversion must be refused with a non-zero exit\nstderr:\n%s", stderr)
	}

	if !strings.Contains(stderr, "Refusing to convert: package example/fup") {
		t.Errorf("the human-readable refusal line is missing\nstderr:\n%s", stderr)
	}

	requireStderrLine(t, stderr, dir, "main.go", "(19,12): error GO2CS2016: *U is converted to J, whose unexported method m it satisfies only through example/fup/lib.hidden's m, promoted from package example/fup/lib. The adapter reaches that method through the embedded field hidden, which is unexported in package example/fup/lib and so cannot be reached from example/fup. go2cs refuses this conversion")
}

// TestForeignUnexportedPromotionSites: each conversion form the gate reads is refused, and each near miss converts.
func TestForeignUnexportedPromotionSites(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		refused int
	}{
		// Refused: a method behind an unexported field, where lib's struct has no member for it: a value of lib.Half does not meet hidden.
		{"half", `type V struct{ lib.Half }; func main() { _ = lib.CallM(&V{}) }`, 1},
		{"half, every form", `type V struct{ lib.Half }; func f() (*V, error) { return &V{}, nil }; func main() { i, err := lib.I(nil), error(nil); i, err = f(); m := map[lib.I]int{&V{}: 1}; _ = m[&V{}]; _ = i == &V{}; _ = lib.F(&V{}); _ = err }`, 5},
		{"half, the foreign type itself", `func main() { var i lib.I = &lib.Half{}; _ = i }`, 1},
		{"a generic type over a type parameter, through a generic type", `type G[E any] struct{ lib.Marks; e E }; func f[E any]() { lib.Kept[*G[E]]{V: &G[E]{}}.Do() }; func main() { f[int]() }`, 1},

		// Converts: every form of conversion of a U to lib.I, which U meets only through the unexported interface field of lib.Wrap. lib's
		// Wrap has the method as a member (row SealedInterfaceHiddenField runs them).
		{"argument", `func main() { _ = lib.CallM(U{}) }`, 0},
		{"pointer argument", `func main() { _ = lib.CallM(&U{}) }`, 0},
		{"typed var", `func main() { var i lib.I = U{}; _ = i }`, 0},
		{"assignment", `func main() { var i lib.I; i = U{}; _ = i }`, 0},
		{"return", `func f() lib.I { return U{} }; func main() { _ = f() }`, 0},
		{"composite", `func main() { _ = []lib.I{U{}, U{}} }`, 0},
		{"map value", `func main() { _ = map[string]lib.I{"a": U{}} }`, 0},
		{"struct field", `type H struct{ I lib.I }; func main() { _ = H{I: U{}} }`, 0},
		{"send", `func main() { c := make(chan lib.I, 1); c <- U{} }`, 0},
		{"conversion", `func main() { _ = lib.I(U{}) }`, 0},
		{"variadic", `func g(is ...lib.I) {}; func main() { g(U{}, &U{}) }`, 0},
		{"comparison", `func main() { var i lib.I; _ = i == U{} }`, 0},
		{"closure return", `func main() { f := func() lib.I { return U{} }; _ = f }`, 0},
		{"multi-value assignment", `func f() (U, error) { return U{}, nil }; func main() { var i lib.I; var err error; i, err = f(); _, _ = i, err }`, 0},
		{"multi-value var", `func f() (U, U) { return U{}, U{} }; func main() { var i, j lib.I = f(); _, _ = i, j }`, 0},
		{"multi-value return", `func f() (U, error) { return U{}, nil }; func g() (lib.I, error) { return f() }; func main() { _, _ = g() }`, 0},
		{"multi-value argument", `func f() (U, U) { return U{}, U{} }; func g(a, b lib.I) {}; func main() { g(f()) }`, 0},
		{"redeclared by define", `func f() (U, error) { return U{}, nil }; func main() { var i lib.I; i, err := f(); _, _ = i, err }`, 0},
		{"switch case", `func main() { var i lib.I; switch i { case U{}: } }`, 0},
		{"switch tag", `func main() { var i lib.I; switch (U{}) { case i: } }`, 0},
		{"map index", `func main() { m := map[lib.I]int{}; _ = m[U{}] }`, 0},
		{"delete", `func main() { m := map[lib.I]int{}; delete(m, U{}) }`, 0},
		{"append", `func main() { var s []lib.I; s = append(s, U{}); _ = s }`, 0},
		{"range assignment", `func main() { var i lib.I; for _, i = range []U{{}} {}; _ = i }`, 0},
		{"type argument", `func main() { _ = lib.F(U{}) }`, 0},
		{"explicit type argument", `func main() { _ = lib.F[U](U{}) }`, 0},
		{"no rival", `type X struct{ lib.Wrap }; func main() { var i lib.I = X{lib.NewWrap()}; _ = i }`, 0},
		{"unexported interface field, the foreign type itself", `func main() { var i lib.I = lib.NewWrap(); _ = i }`, 0},
		{"type parameter in the signature", `type G struct{ lib.Of[int] }; func main() { var i lib.Valuer[int] = G{}; _ = i }`, 0},

		{"void method naming a type parameter, through a proxy", `type G struct{ lib.Of[int] }; func main() { lib.Put(&G{}, 1); lib.Put(&lib.Of[int]{}, 1) }`, 0},
		{"void method naming a type parameter, through a witness", `type G struct{ lib.Of[int] }; func main() { lib.PutZero(&G{}, 1); lib.PutZero(&lib.Of[int]{}, 1) }`, 0},
		{"void method naming a type parameter, through a generic type", `type G struct{ lib.Of[int] }; func main() { lib.KeptPut[int, *G]{V: &G{}}.Do(1); lib.KeptPut[int, *lib.Of[int]]{V: &lib.Of[int]{}}.Do(1) }`, 0},

		// Recorded for the adapter instead (TestForeignPromotionRecords).
		{"reachable, with a rival", `type R struct{ lib.T }; func (R) m() string { return "main.m" }; func main() { _ = lib.CallM(R{}); _ = lib.F(R{}) }`, 0},
		{"reachable, value result", `type R struct{ *lib.T }; func main() { _ = lib.CallM(R{}); _ = lib.CallM(&R{}) }`, 0},
		{"unexported struct field on the path", `type W struct{ lib.Outer }; func (W) m() string { return "main.m" }; func main() { var i lib.I = W{}; _ = i }`, 0},
		{"interface below an unexported struct field, with a rival", `type W struct{ lib.Deep }; func (W) m() string { return "main.m" }; func main() { var i lib.I = W{}; _ = i; _ = lib.F(&W{}) }`, 0},
		{"interface below an unexported struct field, a type declared over that struct", `type W lib.Deep; func main() { var i lib.I = W{}; _ = i }`, 0},
		{"the other package's own types", `func main() { _ = lib.CallM(lib.Fn(nil)); _ = lib.Any(lib.T{}); _ = lib.Any(lib.Outer{}); _ = lib.CallM(lib.Outer{}) }`, 0},
		{"the other package's own generic type, its parameter in the signature", `func main() { var i lib.Valuer[int] = lib.Of[int]{}; _ = i }`, 0},
		{"void marker with a rival", `type V struct{ lib.UnimplementedSealed }; func (V) mustEmbedSealed() {}; func main() { _ = lib.Greet(V{}) }`, 0},
		{"void method, through a proxy", `type G struct{ lib.Marks }; func main() { lib.Marked(&G{}); lib.Marked(&lib.Marks{}) }`, 0},
		{"void method, through a witness", `type G struct{ lib.Marks }; func main() { lib.MarkedZero(&G{}); lib.MarkedZero(&lib.Marks{}) }`, 0},
		{"void method, through a generic type", `type G struct{ lib.Marks }; func main() { lib.Kept[*G]{V: &G{}}.Do(); lib.Kept[*lib.Marks]{V: &lib.Marks{}}.Do() }`, 0},
		{"a closed generic type, through a generic type", `type G[E any] struct{ lib.Marks; e E }; func main() { lib.Kept[*G[int]]{V: &G[int]{}}.Do() }`, 0},
		{"a value over a type parameter, through a generic type", `type G[E any] struct{ *lib.Marks; e E }; func f[E any]() { lib.Kept[G[E]]{V: G[E]{Marks: &lib.Marks{}}}.Do() }; func main() { f[int]() }`, 0},
		{"generic type, no type parameter in the signature", `type G struct{ lib.Of[int] }; func main() { var i lib.Counter = &G{}; _ = i }`, 0},

		// Near misses: no conversion to an interface with lib's unexported method, an interface FIELD promotion,
		// the exported method alone, a type assertion (asked at run time; KnownIssues names it), and the sealed
		// marker: a void unexported method with no rival, whose adapter stub is a no-op as its Go body is.
		{"any", `func main() { var a any = U{}; _ = a }`, 0},
		{"exported only", `type N interface{ Name() string }; func main() { var n N = U{}; _ = n }`, 0},
		{"interface field", `type S struct{ lib.Sentinel }; func main() { _ = lib.IsMarked(S{lib.Mark}); var s lib.Sentinel = S{lib.Mark}; _ = s }`, 0},
		{"own package", `type I2 interface{ m() string }; func main() { var i I2 = U{}; _ = i }`, 0},
		{"type assertion", `func main() { var a any = U{}; _, _ = a.(lib.I) }`, 0},
		{"sealed marker", `type V struct{ lib.UnimplementedSealed }; func (V) Hello() string { return "hi" }; func main() { _ = lib.Greet(V{}); _ = lib.Greet(&V{}); var s lib.Sealed = V{}; _ = s }`, 0},
		{"sealed marker, default method", `type Q struct{ lib.UnimplementedSealed }; func main() { _ = lib.Greet(Q{}) }`, 0},
		{"define", `func f() (U, error) { return U{}, nil }; func main() { u, err := f(); _, _ = u, err }`, 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := "package main\n\nimport \"example/fup/lib\"\n\ntype U struct{ lib.Wrap }\n\nfunc (U) m() string { return \"main.m\" }\n\n" + c.body + "\n"
			pkg := loadProductionForDir(t, writeForeignUnexportedModule(t, source))
			refusal := refuseForeignUnexportedPromotions(pkg)

			got := 0

			if refusal != nil {
				got = len(refusal.sites)
			}

			if got != c.refused {
				var texts []string

				if refusal != nil {
					for _, site := range refusal.sites {
						texts = append(texts, site.position.String()+": "+site.text)
					}
				}

				t.Fatalf("refused %d site(s), want %d\n%s", got, c.refused, strings.Join(texts, "\n"))
			}
		})
	}
}

// TestForeignPromotionRecords: the methods a pair is recorded with, each with the embeds that lead to it, and none for a
// pair whose adapter is right without one. A constraint proxy records a method with no result too, and its element's own.
func TestForeignPromotionRecords(t *testing.T) {
	const source = `package main

import "example/fup/lib"

type Plain struct{ lib.T }
type Pointer struct{ *lib.T }
type T struct{ lib.T }
type Two struct{ Plain }
type Rival struct{ lib.UnimplementedSealed }

func (Rival) mustEmbedSealed() {}

type Marker struct{ lib.UnimplementedSealed }
type Gen[K any] struct {
	lib.Of[K]
	k K
}
type Counted struct{ lib.Of[int] }
type Proxied struct{ lib.Marks }
type Witnessed struct{ *lib.Marks }
type Carried struct{ lib.Marks }
type Hidden struct{ lib.Outer }
type OverDeep struct{ *lib.Deep }

func (OverDeep) m() string { return "main.m" }

type Effect struct{ lib.Acting }

type Both interface {
	lib.I
	Name() string
}

func main() {
	_ = []lib.I{Plain{}, &Plain{}, Pointer{}, T{}, Two{}}
	_ = Both(Plain{})
	_ = lib.Greet(Rival{})
	_ = lib.Greet(Marker{})
	_ = []lib.Counter{&Gen[int]{}, &Gen[string]{}, &Counted{}}
	_, _ = lib.Marked(&Proxied{}), lib.Marked(&lib.Marks{})
	_, _ = lib.MarkedZero(&Witnessed{}), lib.MarkedZero(Witnessed{})
	lib.Kept[*Carried]{V: &Carried{}}.Do()
	_ = []string{lib.CallM(Hidden{}), lib.CallM(OverDeep{}), lib.CallM(&OverDeep{})}
	_ = lib.Sealed(Effect{})
	_ = []string{lib.CallM(lib.Fn(nil)), lib.CallM(lib.T{}), lib.CallM(lib.Outer{})}
	_ = []string{lib.Any(&lib.T{}), lib.Any(lib.Outer{})}
	_ = lib.Valuer[int](lib.Of[int]{})
}
`

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	isolateConverterPathGlobals(t)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(t.TempDir(), "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(writeForeignUnexportedModule(t, source)); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	packageInfo := readGenerated(t, filepath.Join(options.go2csPath, "src", "example", "fup", "package_info.cs"))
	var got []string

	for _, line := range strings.Split(packageInfo, "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "[assembly: GoForeignPromotion(") {
			got = append(got, line)
		}
	}

	want := []string{
		`[assembly: GoForeignPromotion(typeof(Carried), "mark", "Marks", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(Counted), "n", "Of", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(Effect), "mustEmbedSealed", "Acting")]`,
		`[assembly: GoForeignPromotion(typeof(Gen<>), "n", "Of", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(Hidden), "m", "Outer", Forwarded = true)]`,
		`[assembly: GoForeignPromotion(typeof(OverDeep), "m", "Deep", Forwarded = true)]`,
		`[assembly: GoForeignPromotion(typeof(Plain), "m", "T")]`,
		`[assembly: GoForeignPromotion(typeof(Pointer), "m", "T")]`,
		`[assembly: GoForeignPromotion(typeof(Proxied), "mark", "Marks", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(Rival), "mustEmbedSealed", "UnimplementedSealed")]`,
		`[assembly: GoForeignPromotion(typeof(T), "m", "ΔT")]`,
		`[assembly: GoForeignPromotion(typeof(Two), "m", "Plain.T")]`,
		`[assembly: GoForeignPromotion(typeof(Witnessed), "mark", "Marks", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(go.example.fup.lib_package.Fn), "m")]`,
		`[assembly: GoForeignPromotion(typeof(go.example.fup.lib_package.Marks), "mark", PointerReceiver = true)]`,
		`[assembly: GoForeignPromotion(typeof(go.example.fup.lib_package.Of<>), "v", Signature = new[] { "E" })]`,
		`[assembly: GoForeignPromotion(typeof(go.example.fup.lib_package.Outer), "m", Forwarded = true)]`,
		`[assembly: GoForeignPromotion(typeof(go.example.fup.lib_package.T), "m")]`,
	}

	if !slices.Equal(got, want) {
		t.Errorf("recorded:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestForeignPromotionStubWarnsUnderItsOwnCode: another package's own type whose method the adapter cannot call converts,
// with one warning, under a code that is not the refusal's.
func TestForeignPromotionStubWarnsUnderItsOwnCode(t *testing.T) {
	const source = `package main

import "example/fup/lib"

func main() {
	_ = lib.Any(lib.Over{})
	_ = lib.Any(lib.Over{})
}
`

	stderr, err := runConverterOnFixture(t, writeForeignUnexportedModule(t, source), "CGO_ENABLED=0")

	if err != nil {
		t.Fatalf("the conversion must succeed: %v\nstderr:\n%s", err, stderr)
	}

	if got := strings.Count(stderr, "warning "+diagnosticForeignPromotionStub+": example/fup/lib.Over is converted to an interface whose unexported method m is package example/fup/lib's"); got != 1 {
		t.Errorf("%d %s warning(s), want 1\nstderr:\n%s", got, diagnosticForeignPromotionStub, stderr)
	}

	if strings.Contains(stderr, diagnosticForeignUnexportedPromotionRefused) {
		t.Errorf("the warning must not use the refusal's code\nstderr:\n%s", stderr)
	}
}

// TestForeignUnexportedPromotionCannotBeDowngraded: -warn refuses the code, naming why.
func TestForeignUnexportedPromotionCannotBeDowngraded(t *testing.T) {
	_, err := parseWarnCodes(diagnosticForeignUnexportedPromotionRefused)

	if err == nil || !strings.Contains(err.Error(), "silent") {
		t.Fatalf("parseWarnCodes(%s) = %v, want a refusal naming its silent downgrade", diagnosticForeignUnexportedPromotionRefused, err)
	}
}
