package lib

import "fmt"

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

func (UnimplementedSealed) Hello() string    { return "unimplemented" }
func (UnimplementedSealed) mustEmbedSealed() {}

func Greet(s Sealed) string { return s.Hello() }

// Acting supplies a marker that does something.
type Acting struct{}

func (Acting) Hello() string    { return "acting" }
func (Acting) mustEmbedSealed() { fmt.Println("marked") }

// Wrap meets I only through its unexported interface field, which another package cannot reach; Outer meets it through an
// unexported struct field.
type hidden interface {
	m() string
	Name() string
}

type Wrap struct{ hidden }

func NewWrap() Wrap { return Wrap{T{}} }

type inner struct{}

func (inner) m() string { return "inner.m" }

type Outer struct{ inner }

func (Outer) Name() string { return "Outer" }

// Deep meets I through an interface below an unexported struct field, and has it itself in C#.
type deep struct{ I }
type Deep struct{ deep }

// Of's v names its type parameter and its n does not.
type Of[E any] struct{ V E }

func (o Of[E]) v() E    { return o.V }
func (o *Of[E]) n() int { return 1 }

type Valuer[E any] interface{ v() E }
type Counter interface{ n() int }

// Fn meets I with a method of its own, on a type whose pair with I this package leaves to its importers, as it leaves
// every pair with the unexported anyM.
type Fn func() string

func (f Fn) m() string  { return f() }
func (Fn) Name() string { return "Fn" }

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

func Marked[X Marker](x X) X        { x.mark(); return x }
func MarkedZero[X Marker](x X) bool { var z X; x.mark(); return any(z) == nil }

// Kept and KeptPut are generic types whose methods call the void methods.
type Kept[X Marker] struct{ V X }

func (k Kept[X]) Do() { k.V.mark() }

type KeptPut[E any, X Putter[E]] struct{ V X }

func (k KeptPut[E, X]) Do(e E) { k.V.put(e) }
