// Package shape owns the constraint and the generics; every element it is
// instantiated at below lives in another package or is reached from one.
package shape

// Named is satisfied by a pointer (elem.Item, Own) or a value (elem.Tag).
type Named interface {
	Name() string
	Rename(s string) Named
}

// Box is the generic type whose instantiations two assemblies must agree on.
type Box[T Named] struct {
	V T
}

func Wrap[T Named](v T) Box[T] { return Box[T]{V: v} }

func (b Box[T]) Label() string { return "box(" + b.V.Name() + ")" }

// Describe forwards into an unexported generic under the same constraint.
func Describe[T Named](v T) string { return describe(v) }

func describe[T Named](v T) string { return "describe " + v.Rename("~").Name() }

// IdentInline spells the pointer-method idiom inline: its witness names the lift.
func IdentInline[S any, P interface {
	*S
	Name() string
}](s S) string {
	return "inline " + P(&s).Name()
}

// PtrTo is a generic constraint: the witness cannot be enumerated eagerly.
type PtrTo[S any] interface {
	*S
	Name() string
}

func Ident[S any, P PtrTo[S]](s S) string { return "ident " + P(&s).Name() }

// Own is an element declared beside the constraint.
type Own struct{ N string }

func (o *Own) Name() string { return "own:" + o.N }

func (o *Own) Rename(s string) Named { o.N += s; return o }

// OwnVal is a VALUE element declared beside the constraint: this package and
// an importer must name one witness for it, or Box[OwnVal] is two C# types.
type OwnVal string

func (v OwnVal) Name() string { return "ownval:" + string(v) }

func (v OwnVal) Rename(s string) Named { return v + OwnVal(s) }

// OwnValBox mints Box[OwnVal] in the home package.
func OwnValBox(v OwnVal) any { return Wrap(v) }

// Getter is a GENERIC constraint; Holder carries a value of another package under it.
type Getter[U any] interface{ Get() U }

type Holder[T Getter[U], U any] struct{ V T }

func (h Holder[T, U]) Got() U { return h.V.Get() }

// Slot is a generic type under the inline idiom that this package never instantiates: only an importer does. Its
// pointer-method parameter shares IdentInline's name and position, and each method's receiver keeps it as the type
// declares it.
type Slot[S any, P interface {
	*S
	Name() string
}] struct{ V S }

func (s Slot[S, P]) Size() int { return 1 }

func (s *Slot[S, P]) Ptr() P { return &s.V }

// Namer is the part of Slot's constraint that Via converts P to.
type Namer interface{ Name() string }

// Via converts P to a non-empty interface inside a method of the unselected type.
func (s *Slot[S, P]) Via() Namer { return P(&s.V) }

// Slots is a slice kind under the same inline idiom, also instantiated only by an importer: At answers the address of
// an element as P, so a write through it reaches the slice.
type Slots[S any, P interface {
	*S
	Name() string
	Rename(s string) Named
}] []S

func (v Slots[S, P]) Len() int { return len(v) }

func (v Slots[S, P]) At(i int) P { return &v[i] }
