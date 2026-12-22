// pointerMethodConstraint_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/build"
	"go/types"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// The pointer-method constraint idiom, `[T any, PT interface{ *T; M() }]`: PT erases to its box and its methods ride a
// shape witness (pointerMethodCore, shapeWitness.go). The behavioral guard is PointerMethodConstraint; these rows pin
// the predicate, the selection of both spellings, and the three shapes the witness still refuses by name.

const pointerMethodFixture = `package pm

type Ref struct{ N int }

func (r *Ref) Set(s string) { r.N = len(s) }

type Setter[T any] interface {
	*T
	Set(string)
}

func Named[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

func Inline[T any, PT interface {
	*T
	Set(string)
}](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}

func MethodValue[T any, PT Setter[T]](s string) T {
	var v T
	f := PT(&v).Set // REFUSED method-value
	f(s)
	return v
}

func ToInterface[T any, PT Setter[T]](s string) T {
	var v T
	var i interface{ Set(string) } = PT(&v) // CONVERTS to-interface
	i.Set(s)
	return v
}

type Pair[K any] struct{ A K }

func (p *Pair[K]) Set(string) {}

func (r *Ref) Get() string { return "" }

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

func setOnly[T any, PT Setter[T]](p PT) { p.Set("x") }

func Narrower[T any, PT SetGetter[T]](p PT) {
	setOnly[T, PT](p) // BRIDGED narrower-forward
}

type Labeled[T any, L any] interface {
	*T
	Set(string)
	Label() L
}

func (r *Ref) Label() string { return "" }

func Unmapped[T any, PT Labeled[T, string]](p PT) {
	setOnly[T, PT](p) // REFUSED unmapped-forward
}

type Conv[A any, T any] interface {
	*T
	Conv(A) A
}

type ConvPlus[T any] interface {
	*T
	Conv(string) string
}

func (r *Ref) Conv(s string) string { return s }

func convOne[T any, PT Conv[string, T]](p PT) { p.Conv("x") }

func Concrete[T any, PT ConvPlus[T]](p PT) {
	convOne[T, PT](p) // REFUSED concrete-forward
}

type KV[K comparable, V any, T any] interface {
	*T
	Put(K, V)
}

type VK[V any, K comparable, T any] interface {
	*T
	Put(K, V)
}

func (r *Ref) Put(int, int) {}

func pairOne[K comparable, V any, T any, PT KV[K, V, T]](p PT, k K, v V) { p.Put(k, v) }

func Repeated[X comparable, T any, PT VK[X, X, T]](p PT, x X) {
	pairOne[X, X, T, PT](p, x, x) // REFUSED repeated-forward
}

func Use() {
	_ = Named[Ref]("a") // ALLOWED
	_ = Inline[Ref]("b")
	_ = MethodValue[Ref]("c")
	_ = ToInterface[Ref]("d")
	_ = Named[Pair[int]]("e") // REFUSED generic-pointer
	var r Ref
	Narrower[Ref](&r)
	Unmapped[Ref](&r)
	Concrete[Ref](&r)
	Repeated[int, Ref](&r, 1)
}
`

// TestPointerMethodCoreRecognizesTheIdiom: the predicate takes the single non-tilde term *T beside methods, inline or
// named or through an embedded core, and nothing else: a methodless [P *T] stays the plain erasure (interfacePointerTerm),
// and a tilde, a second term or a term that is not a sibling type parameter's pointer declines.
func TestPointerMethodCoreRecognizesTheIdiom(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "pmc", `package pmc

type M interface{ M() }

type Core[T any] interface {
	*T
	M()
}

type Embedded[T any] interface {
	Core[T]
	N()
}

type Ptr[T any] = *T

func named[T any, PT Core[T]]()                     {}
func inline[T any, PT interface{ *T; M() }]()        {}
func embedded[T any, PT Embedded[T]]()              {}
func methodless[T any, P *T]()                      {}
func aliased[T any, PT interface{ Ptr[T]; M() }]()  {}
func tilde[T any, PT interface{ ~*T; M() }]()        {}
func twoTerms[T, U any, PT interface{ *T | *U; M() }]() {}
func concrete[PT interface{ *int; M() }]()          {}
func methodsOnly[T any, PT M]()                     {}
`)

	want := map[string]bool{"named": true, "inline": true, "embedded": true, "aliased": true, "methodless": false, "tilde": false, "twoTerms": false, "concrete": false, "methodsOnly": false}
	scope := pkg.Types.Scope()

	for name, expected := range want {
		fn := scope.Lookup(name).(*types.Func)
		tps := fn.Type().(*types.Signature).TypeParams()
		last := tps.At(tps.Len() - 1)

		if _, got := pointerMethodCore(last); got != expected {
			t.Errorf("%s: pointerMethodCore = %v, want %v", name, got, expected)
		}
	}
}

// TestPointerMethodIdiomIsSelectedAndRefusedOnlyWhereStageOneStops: both spellings are selected for a witness, and the
// three shapes the witness does not carry are refused (GO2CS2013) on their own lines and nowhere else: a method value
// through PT, a pointer to a generic type, and PT forwarded to a callee whose constraint its own neither is nor embeds
// nor reaches through a bridge (one of its type arguments, string, is none of the callee's). The narrower forward a
// bridge joins converts (TestPointerMethodNarrowerForwardPassesABridge).
// PT converted to a non-empty interface converts, through its dynamic type.
func TestPointerMethodIdiomIsSelectedAndRefusedOnlyWhereStageOneStops(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "pm", pointerMethodFixture)
	refusal := prepareShapeWitness(pkg)

	var selected []string

	for object := range shapeWitnessDecls {
		selected = append(selected, object.Name())
	}

	sort.Strings(selected)

	if fmt.Sprint(selected) != fmt.Sprint([]string{"Concrete", "Inline", "MethodValue", "Named", "Narrower", "Repeated", "ToInterface", "Unmapped", "convOne", "pairOne", "setOnly"}) {
		t.Errorf("selected %v, want both spellings, the two refused bodies and the forwarding functions", selected)
	}

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds five refused shapes")
	}

	reasons := map[string]string{
		"REFUSED method-value":     "needs a witness delegate",
		"REFUSED generic-pointer":  "is not to a non-generic named type this package can name",
		"REFUSED unmapped-forward": "forwards a witness for",
		"REFUSED concrete-forward": "forwards a witness for",
		"REFUSED repeated-forward": "forwards a witness for",
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range reasons {
		line := shapeWitnessFixtureLine(t, pointerMethodFixture, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
	}
}

// TestPointerMethodIdiomHelperShapesEmitTheBox pins the idiom's helper shapes P3 read at 05b4ba4466, each of which
// converted with no diagnostic and could not compile: a *T parameter converted to PT, a goroutine started through
// PT, a PT local passed on, compared, boxed into an interface and asserted back, and a PT parameter passed on with
// explicit type arguments, directly and from a closure. A PT value renders as ж<T>, so each passes the box; the
// behavioral guard is PointerMethodConstraint (helpers.go).
func TestPointerMethodIdiomHelperShapesEmitTheBox(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pthelpers\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Tally struct{ N int }

func (t *Tally) Set(s string) { t.N += len(s) }
func (t *Tally) Get() string  { return "" }

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

func Direct[T any, PT SetGetter[T]](v *T, s string) string {
	PT(v).Set(s)
	q := PT(v)
	return q.Get()
}

func StartSet[T any, PT SetGetter[T]](v *T, s string) {
	go PT(v).Set(s)
}

func setVia[T any, PT SetGetter[T]](p PT, s string) { p.Set(s) }

func Inferred[T any, PT SetGetter[T]](s string) string {
	var v T
	p := PT(&v)
	setVia(p, s)
	return p.Get()
}

func Compare[T any, PT SetGetter[T]]() (bool, bool) {
	var v T
	q := PT(&v)
	r := PT(&v)
	var x any = q
	back := x.(PT)
	return q == r, back == q
}

type Ptr[T any] = *T

type AliasSetter[T any] interface {
	Ptr[T]
	Set(string)
}

func ViaAlias[T any, PT AliasSetter[T]](v *T) { PT(v).Set("a") }

func storeVia[T any, P Ptr[T]](p P, v T) { *p = v }

func FromClosure[T any, PT SetGetter[T]](n int, p PT) string {
	if n == 0 {
		return p.Get()
	}
	f := func() string { return FromClosure[T, PT](n-1, p) }
	return f()
}

func main() {
	var t Tally
	Direct[Tally](&t, "a")
	StartSet[Tally](&t, "b")
	Inferred[Tally]("c")
	Compare[Tally]()
	FromClosure[Tally](1, &t)
	ViaAlias[Tally](&t)
	storeVia(&t, Tally{})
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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pthelpers", "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"a *T parameter converted to PT is the pointer, so the parameter needs no deref alias", "Direct<T, PTΔSetGetter>(ж<T> v, @string s)"},
		{"a goroutine through PT goes through the witness, its receiver read at the statement", "goǃ((ᴛ0, ᴛ1) => PTΔSetGetter.Set(ᴛ0, ᴛ1), v, s);"},
		{"a PT local passes itself", "setVia<T, PTΔSetGetter>(p, s);"},
		{"PT locals compare as themselves", "AreEqual(q, r)"},
		{"a PT local boxes as itself", "any x = q.OrTypedNil();"},
		{"an assertion to PT asserts the pointer", "x._<ж<T>>()"},
		{"a PT parameter passed on from a closure is the box", "FromClosure<T, PTΔSetGetter>(n - 1, p);"},
		{"an aliased pointer term is a type-set term, not a base", "//  Type constraints: Ptr[T]"},
		{"an aliased methodless pointer term erases", "storeVia<T>(ж<T> Ꮡp, T v)"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	for _, wrong := range []string{"Ꮡq", "(Ꮡp, s)", "_<PT>", "p.Value", "v.Value.Set", "ref var v = ref Ꮡv", "Ptr.Value<T>"} {
		if strings.Contains(main, wrong) {
			t.Errorf("the emission still holds %s", wrong)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// TestPointerMethodNarrowerForwardPassesABridge: PT forwarded to a callee whose constraint is another interface of the
// package that PT's own constraint satisfies passes a bridge witness (shapeWitnessViaArg), a static witness of the
// callee's interface forwarding each method to the caller's: a narrower named constraint, two inline constraints
// spelled alike, and a callee whose type arguments reorder the caller's. No forward adds a witness parameter to the
// caller, and each bridge is declared once, generic over the callee interface's own type parameters. The behavioral
// guard is PointerMethodConstraint (forwards.go).
func TestPointerMethodNarrowerForwardPassesABridge(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/ptbridge\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Tally struct{ N int }

func (t *Tally) Set(s string) { t.N += len(s) }
func (t *Tally) Get() string  { return "" }
func (t *Tally) Put(n int)    { t.N += n }
func (t *Tally) Peek() int    { return t.N }

type Setter[T any] interface {
	*T
	Set(string)
}

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

func setOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

func Narrower[T any, PT SetGetter[T]](p PT, s string) { setOne[T, PT](p, s) }

func inlineSet[T any, PT interface {
	*T
	Set(string)
}](p PT, s string) {
	p.Set(s)
}

func InlineForward[T any, PT interface {
	*T
	Set(string)
}](p PT, s string) {
	inlineSet[T, PT](p, s)
}

type Putter[V any, T any] interface {
	*T
	Put(V)
}

type Holder[T any, V any] interface {
	*T
	Put(V)
	Peek() V
}

func putOne[T any, V any, PT Putter[V, T]](p PT, v V) { p.Put(v) }

func Reordered[T any, V any, PT Holder[T, V]](p PT, v V) { putOne[T, V, PT](p, v) }

func main() {
	var t Tally
	Narrower[Tally](&t, "a")
	InlineForward[Tally](&t, "b")
	Reordered[Tally](&t, 3)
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

	out := filepath.Join(options.go2csPath, "src", "example.com", "ptbridge")
	main := readGenerated(t, filepath.Join(out, "main.cs"))
	info := readGenerated(t, filepath.Join(out, "package_info.cs"))

	for _, arm := range []struct{ name, text, want string }{
		{"a narrower forward passes the bridge", main, "setOne<T, SetterΔshapeViaSetGetter<ж<T>, T, PTΔSetGetter>>(p, s);"},
		{"the narrower forward's caller keeps its arity", main, "Narrower<T, PTΔSetGetter>(ж<T> p, @string s)"},
		{"two inline constraints spelled alike are bridged", main, "inlineSet<T, inlineSet_PTΔshapeViaInlineForward_PT<ж<T>, T, PTΔInlineForward_PT>>(p, s);"},
		{"a reordering forward names its positions", main, "putOne<T, V, PutterΔshapeViaHolderΔ1Δ0<ж<T>, V, T, PTΔHolder>>(p, v);"},
		{"the reordering caller keeps its arity", main, "Reordered<T, V, PTΔHolder>(ж<T> p, V v)"},
		{"the bridge forwards to the caller's witness", info, "readonly partial struct SetterΔshapeViaSetGetter<TΔself, T, W> : SetterΔshape<TΔself, T> where W : struct, SetGetterΔshape<TΔself, T> { public static void Set(TΔself self, @string p0) => W.Set(self, p0); }"},
		{"a reordering bridge instantiates the caller at its own parameters", info, "PutterΔshapeViaHolderΔ1Δ0<TΔself, V, T, W> : PutterΔshape<TΔself, V, T> where W : struct, HolderΔshape<TΔself, T, V>"},
	} {
		if !strings.Contains(arm.text, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	if strings.Contains(main, "Δmainꓸ") {
		t.Errorf("a forward added an extra witness parameter:\n%s", main)
	}

	if n := strings.Count(info, "struct SetterΔshapeViaSetGetter<"); n != 1 {
		t.Errorf("SetterΔshapeViaSetGetter declared %d times, want once", n)
	}
}

// The pointer-method idiom where nothing in the package instantiates the function (golang.org/x/tools'
// inspector.All, instantiated only by its importers): THE PREDICATE does not keep it, so no witness is emitted, while
// the parameter is still erased to its box.
const unwitnessedPointerMethodFixture = `package upm

type Node interface{ Pos() int }

type Lit struct{ v int }

func (l *Lit) Pos() int { return l.v }

func kind(n Node) string {
	if _, ok := n.(*Lit); ok {
		return "lit"
	}
	return "other"
}

func KindOf[N interface {
	*S
	Node
}, S any]() string {
	var a any = (N)(nil) // ALLOWED empty interface
	_ = a
	return kind((N)(nil)) // CONVERTS unwitnessed-argument
}

func AsNode[N interface {
	*S
	Node
}, S any](n N) Node {
	return n // CONVERTS unwitnessed-return
}

func PosOf[N interface {
	*S
	Node
}, S any](n N) int {
	return n.Pos() // CONVERTS method-call through its own witness
}

func PosValue[N interface {
	*S
	Node
}, S any](n N) int {
	f := n.Pos // REFUSED method-value
	return f()
}

func Next[N interface {
	*S
	Node
	Next() N
}, S any](n N) int {
	return n.Next().Pos() // REFUSED self-referential
}

func Witnessed[N interface {
	*S
	Node
}, S any]() string {
	return kind((N)(nil)) // CONVERTS witnessed
}

func Methodless[P *S, S any](p P) any {
	return p // ALLOWED methodless core
}

type Box[N interface {
	*S
	Node
}, S any] struct{ s S }

func (b Box[N, S]) Pos() int {
	return N(&b.s).Pos() // REFUSED generic-type-method
}

func (b Box[N, S]) Size() int {
	return 1 // ALLOWED generic-type-method selecting none
}

type PN[S any] interface {
	*S
	Node
}

type Sel[S any, N PN[S]] struct{ s S }

func (x Sel[S, N]) Pos() int {
	return N(&x.s).Pos() // CONVERTS named-constraint type method
}

func (x *Sel[A, B]) Ptr() B {
	return B(&x.s) // ALLOWED renamed receiver
}

type Bag[S any, N interface {
	*S
	Node
}] struct{ s S }

func (g Bag[S, N]) Size() int { return 1 }

func Use() { _ = Witnessed[*Lit](); _ = Sel[Lit, *Lit]{}.Pos() }
`

// TestUnwitnessedPointerMethodConvertsToInterface: a value of an UNWITNESSED pointer-method parameter converted to a
// non-empty interface is the box of an unknown T, which implements nothing in C# statically (CS1503 in the x/text
// census, through x/tools' inspector.All). It is not refused: it converts through the dynamic type at run time, and
// the second half reads that emission. A declaration whose body selects a method through one is WITNESSED from its own
// source (class B), so nothing in the package need instantiate it: PosOf's call converts, and PosValue's method VALUE
// is refused for the witness delegate go2cs does not emit. A pointer-method position the witness cannot take (Next's
// self-referential constraint) stays unwitnessed, and a method through it is refused by name (GO2CS2013): it would be
// read off the dereferenced T, which has no methods in C# (CS1929, found by the UnwitnessedPointerMethodNearMiss row).
// A method of a generic type is refused the same way when it selects a method through its receiver's pointer-method
// parameter (Box.Pos): an unselected type keeps that parameter as itself in each receiver, with no witness for its
// methods. Box.Size, which selects none, converts, and its receiver keeps N though Witnessed's N shares its position.
// The witnessed sibling converts the same way (its clause is dropped as well), and a conversion to an empty interface
// and a methodless pointer core are not refused.
func TestUnwitnessedPointerMethodConvertsToInterface(t *testing.T) {
	pkg := loadShapeWitnessFixture(t, "upm", unwitnessedPointerMethodFixture)
	refusal := prepareShapeWitness(pkg)

	var selected []string

	for object := range shapeWitnessDecls {
		selected = append(selected, object.Name())
	}

	sort.Strings(selected)

	if fmt.Sprint(selected) != fmt.Sprint([]string{"PosOf", "PosValue", "Sel", "Witnessed"}) {
		t.Errorf("selected %v, want the instantiated Witnessed and Sel and the method-selecting PosOf and PosValue", selected)
	}

	if refusal == nil {
		t.Fatal("no site was refused; the fixture holds a method value through a witnessed parameter and a method through an unwitnessed one")
	}

	// Box is never instantiated here, so it owns no witness, and its methods' receiver N stays itself (P3, SF2 on the
	// class-B fold): Box's N shares Witnessed's name and position, and must not borrow Witnessed's witness, which would
	// erase it in the receiver only (Size<N, S>(this Box<ж<S>, S>), CS1929 and CS0411 at build).
	box := pkg.Types.Scope().Lookup("Box").Type().(*types.Named)
	witnessed := pkg.Types.Scope().Lookup("Witnessed").Type().(*types.Signature)

	for i := range box.NumMethods() {
		recvN := box.Method(i).Signature().RecvTypeParams().At(0)

		if decl := shapeWitnessDeclOwning(recvN); decl != nil {
			t.Errorf("Box.%s's receiver %s is owned by %s's witness; Box is not selected", box.Method(i).Name(), recvN.Obj().Name(), decl.obj.Name())
		}
	}

	if decl := shapeWitnessDeclOwning(witnessed.TypeParams().At(0)); decl == nil || decl.obj.Name() != "Witnessed" {
		t.Errorf("Witnessed's own N is not owned by its witness")
	}

	// P3's two shapes beside the selected Sel, a type under a NAMED constraint whose N sits at index 1. (a) Bag is never
	// instantiated, and its N shares Sel's name and position: a name match between TYPE declarations would hand it Sel's
	// witness (CS1929 on Bag's receiver). (b) Sel's pointer method renames the type's parameters, so a name match finds
	// nothing for B and leaves it unerased (CS0246). The receiver-owner map answers both by the receiver's own type.
	bag := pkg.Types.Scope().Lookup("Bag").Type().(*types.Named)

	for i := range bag.NumMethods() {
		recvN := bag.Method(i).Signature().RecvTypeParams().At(1)

		if decl := shapeWitnessDeclOwning(recvN); decl != nil {
			t.Errorf("Bag.%s's receiver %s is owned by %s's witness; Bag is not selected", bag.Method(i).Name(), recvN.Obj().Name(), decl.obj.Name())
		}
	}

	sel := pkg.Types.Scope().Lookup("Sel").Type().(*types.Named)

	for i := range sel.NumMethods() {
		recvN := sel.Method(i).Signature().RecvTypeParams().At(1)

		if decl := shapeWitnessDeclOwning(recvN); decl == nil || decl.obj.Name() != "Sel" {
			t.Errorf("Sel.%s's receiver %s is not owned by Sel's witness", sel.Method(i).Name(), recvN.Obj().Name())
		}
	}

	// The CONVERTS lines are in no reason: a refusal there is reported as unexpected below.
	reasons := map[string]string{
		"REFUSED method-value":        "the method value n.Pos through the witnessed type parameter N needs a witness delegate",
		"REFUSED self-referential":    "the method n.Next through the type parameter N of Next reaches nothing",
		"REFUSED generic-type-method": "the method N(&b.s).Pos through the type parameter N of Box reaches nothing",
	}

	got := map[int]string{}

	for _, site := range refusal.sites {
		got[site.position.Line] += site.text + "\n"
	}

	for marker, reason := range reasons {
		line := shapeWitnessFixtureLine(t, unwitnessedPointerMethodFixture, marker)

		if !strings.Contains(got[line], reason) {
			t.Errorf("line %d (%s): want a refusal naming %q, got %q", line, marker, reason, got[line])
		}

		delete(got, line)
	}

	for _, marker := range []string{"CONVERTS unwitnessed-argument", "CONVERTS unwitnessed-return", "CONVERTS method-call through its own witness", "CONVERTS witnessed", "CONVERTS named-constraint type method"} {
		if line := shapeWitnessFixtureLine(t, unwitnessedPointerMethodFixture, marker); got[line] != "" {
			t.Errorf("line %d (%s): converts, but was refused: %s", line, marker, got[line])
			delete(got, line)
		}
	}

	for line, text := range got {
		t.Errorf("unexpected refusal at line %d: %s", line, text)
	}

	// The emission: each conversion position of an unwitnessed parameter's value to Node goes through the dynamic type,
	// never the static adapter route ([GoImplement] over the box of a type parameter, CS1503). Nothing here instantiates
	// the functions, as in a library written for its importers.
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/upmconv\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Node interface{ Pos() int }

func kind(n Node) bool { return n != nil }

func KindOf[N interface {
	*S
	Node
}, S any]() bool {
	return kind((N)(nil))
}

func AsNode[N interface {
	*S
	Node
}, S any](n N) Node {
	return n
}

func Total[N interface {
	*S
	Node
}, S any](ns ...N) int {
	total := 0
	for _, n := range ns {
		var p Node = n
		total += p.Pos()
	}
	return total
}

func Pair[N interface {
	*S
	Node
}, S any](a, b N) []Node {
	return []Node{a, Node(b)}
}

func Arg[N interface {
	*S
	Node
}, S any](n N) bool {
	return kind(n)
}

func Decl[N interface {
	*S
	Node
}, S any](n N) int {
	var p Node = n
	return p.Pos()
}

func Assign[N interface {
	*S
	Node
}, S any](n N) int {
	var p Node
	p = n
	return p.Pos()
}

type holder struct{ n Node }

func Field[N interface {
	*S
	Node
}, S any](n N) holder {
	return holder{n: n}
}

func MapValue[N interface {
	*S
	Node
}, S any](n N) map[int]Node {
	return map[int]Node{0: n}
}

func Send[N interface {
	*S
	Node
}, S any](n N, ch chan Node) {
	ch <- n
}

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

	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "upmconv", "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"a nil value as an argument", "return kind(((any)(((ж<S>)default)).OrTypedNilOf())?._<Node>());"},
		{"a return", "public static Node AsNode<S>(ж<S> n)"},
		{"a return", "return ((any)(n).OrTypedNilOf())?._<Node>();"},
		{"a parameter as an argument", "public static bool Arg<S>(ж<S> n)"},
		{"a parameter as an argument", "return kind(((any)(n).OrTypedNilOf())?._<Node>());"},
		{"a declaration", "public static partial nint Decl<S>(ж<S> n)"}, // partial: its interface call keeps its frame (callerInliningAnalysis.go)
		{"a declaration", "Node p = ((any)(n).OrTypedNilOf())?._<Node>();"},
		{"an assignment", "p = ((any)(n).OrTypedNilOf())?._<Node>();"},
		{"a composite-literal element and an explicit conversion", "public static slice<Node> Pair<S>(ж<S> a, ж<S> b)"},
		{"a composite-literal element and an explicit conversion", "return [((any)(a).OrTypedNilOf())?._<Node>(), ((Node)((any)(b).OrTypedNilOf())?._<Node>())];"},
		{"a struct field", "return new holder(n: ((any)(n).OrTypedNilOf())?._<Node>());"},
		{"a map value", "return new map<nint, Node>{[0] = ((any)(n).OrTypedNilOf())?._<Node>()};"},
		{"a channel send", "ch.ᐸꟷ(((any)(n).OrTypedNilOf())?._<Node>());"},
	} {
		if !strings.Contains(main, arm.want) {
			t.Errorf("%s: missing %s", arm.name, arm.want)
		}
	}

	// A parameter's value alias (`ref var a = ref Ꮡa.DerefOrNull()`) is the pointee, so a conversion that names it
	// boxes S where Go's interface holds the pointer.
	for _, wrong := range []string{"GoImplement", "ᴠNode", "жNode", "DerefOrNull"} {
		if strings.Contains(main, wrong) {
			t.Errorf("the emission still holds the static route %s", wrong)
		}
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// homeInstantiatedInlineIdiomFixture is a generic TYPE under an INLINE pointer-method constraint, instantiated in its
// own package with a pointer and written there as a composite literal. Neither method selects through PT.
const homeInstantiatedInlineIdiomFixture = `package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

func (t Tagged[T, PT]) Size() int { return 1 }

func (t *Tagged[T, PT]) Ptr() PT { return &t.v }

func main() {
	tg := Tagged[Label, *Label]{v: Label{L: "k"}}
	tg.Ptr().Set("tagged")
	fmt.Println(tg.Size(), tg.v)
}
`

// TestHomeInstantiatedInlineIdiomTypeConverts pins NOTE1, the raw-Go stop. The type is selected, so its PT is erased,
// and each method's breadcrumb comment names the constraint: through the receiver's own copy of the constraint, which
// no lift is registered under, it was spelled as Go text and stopped the conversion as an unresolved dynamic type. It
// now names the lift the declaration names. The written instantiation `Tagged[Label, *Label]` renders from the
// resolved type, so it names only the argument the C# type keeps (it named both, CS0305).
func TestHomeInstantiatedInlineIdiomTypeConverts(t *testing.T) {
	isolateConverterPathGlobals(t)
	takeUnresolvedDynamicTypes()

	lines := convertWithoutComments(t, homeInstantiatedInlineIdiomFixture)
	main := strings.Join(lines, "\n")

	if err := unresolvedDynamicTypeError(); err != nil {
		t.Errorf("conversion recorded an unresolved dynamic type: %v", err)
	}

	if count := strings.Count(main, "/* where PT : Tagged_PT<T> (erased: PT renders as ж<T>) */"); count != 3 {
		t.Errorf("the erased PT is named by its lift %d times, want 3 (the type and its two methods)", count)
	}

	if strings.Contains(main, "interface{") {
		t.Errorf("a constraint is spelled as Go text")
	}

	if !strings.Contains(main, "new Tagged<Label>(") {
		t.Errorf("the written instantiation does not render as new Tagged<Label>(…)")
	}

	if t.Failed() {
		t.Logf("main.cs:\n%s", main)
	}
}

// A generic type declared through the pointer-method idiom carries Go's type-parameter list in its record, since its C#
// type parameters are not Go's: the erased form drops PT and the witnessed form holds a witness there. A type with no
// erased parameter, and a type nothing instantiates (which keeps its PT), carry no stamp. Each declaration form the stamp
// is written on has its own arm: a struct, a func type (a delegate, stamped in main.cs), a defined array, slice, map and
// chan, a type over an instantiation, a parameter whose C# name is escaped, and a carrier whose witness parameter is not
// one of Go's arguments.
func TestPointerMethodTypeArgsAreStamped(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pttypeargs\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

type Setter[T any] interface {
	*T
	Set(string)
}

type Tagged[T any, PT interface {
	*T
	Set(string)
}] struct{ v T }

type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

type Reversed[PT Setter[T], T any] struct{ v T }

type Unused[T any, PT Setter[T]] struct{ v T }

type Plain[T any] struct{ v T }

type FnOf[T any, PT Setter[T]] func(T) T
type SliceOf[T any, PT Setter[T]] []T
type ArrayOf[T any, PT Setter[T]] [2]T
type MapOf[T any, PT Setter[T]] map[string]T
type ChanOf[T any, PT Setter[T]] chan T
type OverTagged[T any, PT Setter[T]] Tagged[T, PT]
type Rec[record any, PR Setter[record]] struct{ v record }

type Agent interface{ ID() string }

type pod struct{ id string }

func (p *pod) ID() string { return p.id }

type Funcs[T Agent] struct{ v T }

func (f Funcs[T]) Name() string { return f.v.ID() }

func main() {
	var b Box[Label, *Label]
	b.Put("x")
	fmt.Printf("%T %T %T %T\n", Tagged[Label, *Label]{}, b, Reversed[*Label, Label]{}, Plain[int]{})
	var fn FnOf[Label, *Label] = func(l Label) Label { return l }
	fmt.Printf("%T %T %T\n", fn, SliceOf[Label, *Label]{}, ArrayOf[Label, *Label]{})
	fmt.Printf("%T %T\n", MapOf[Label, *Label]{}, make(ChanOf[Label, *Label]))
	fmt.Printf("%T %T\n", OverTagged[Label, *Label]{}, Rec[Label, *Label]{})
	f := Funcs[*pod]{v: &pod{"p"}}
	fmt.Printf("%T %s\n", f, f.Name())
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

	info := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pttypeargs", "package_info.cs"))
	main := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pttypeargs", "main.cs"))

	for _, arm := range []struct{ name, want string }{
		{"the erased form", `[GoTypeArgs("T", "*T")] [GoValueClone("v")] public partial struct Tagged<T> {}`},
		{"the witnessed form", `[GoTypeArgs("T", "*T")] public partial struct Box<T, PTΔSetter> {}`},
		{"a pointer parameter before its element", `[GoTypeArgs("*T", "T")] [GoValueClone("v")] public partial struct Reversed<T> {}`},
		{"a defined slice", `[GoTypeArgs("T", "*T")] public partial struct SliceOf<T> {}`},
		{"a defined array", `[GoTypeArgs("T", "*T")] public partial struct ArrayOf<T> {}`},
		{"a defined map", `[GoTypeArgs("T", "*T")] public partial struct MapOf<T> {}`},
		{"a defined chan", `[GoTypeArgs("T", "*T")] public partial struct ChanOf<T> {}`},
		{"a type over an instantiation", `[GoTypeArgs("T", "*T")] public partial struct OverTagged<T> {}`},
		{"an escaped parameter name", `[GoTypeArgs("Δrecord", "*Δrecord")] [GoValueClone("v")] public partial struct Rec<Δrecord> {}`},
		{"a carrier", `[GoTypeArgs("T")] [GoValueClone("v")] public partial struct Funcs<T, TΔAgent> {}`},
	} {
		if !strings.Contains(info, arm.want) {
			t.Errorf("%s: missing %s in\n%s", arm.name, arm.want, info)
		}
	}

	if n := strings.Count(info, "GoTypeArgs("); n != 10 {
		t.Errorf("%d stamps, want 10 (none on Unused or Plain):\n%s", n, info)
	}

	if want := `[GoTypeArgs("T", "*T")] public delegate T FnOf<T>(T _)`; !strings.Contains(main, want) {
		t.Errorf("a func type: missing %s in\n%s", want, main)
	}
}
