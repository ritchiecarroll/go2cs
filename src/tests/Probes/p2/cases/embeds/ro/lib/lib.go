package lib

type I interface {
	Name() string
	m() string
}
type V struct{ N string }

func (v V) Name() string { return v.N }
func (v V) m() string    { return v.N + ".m" }

type inner struct{ I }
type Outer struct{ inner }
type POuter struct{ *inner }

// Own has a Name of its own, so of the interface it promotes m alone.
type Own struct{ inner }

func (Own) Name() string { return "Own" }

// Named has a field of the interface's name.
type Named struct {
	inner
	I int
}
type Gen[T any] struct {
	inner
	V T
}

func New() Outer       { return Outer{inner{V{"o"}}} }
func NewP() POuter     { return POuter{&inner{V{"p"}}} }
func NewOwn() Own      { return Own{inner{V{"w"}}} }
func NewNamed() Named  { return Named{inner{V{"n"}}, 1} }
func NewGen() Gen[int] { return Gen[int]{inner{V{"g"}}, 1} }
func Call(i I) string  { return i.Name() + "/" + i.m() }
func Is(v any) string {
	if i, ok := v.(I); ok {
		return i.Name() + " " + i.m()
	}
	return "no"
}

// J declares m again.
type J interface{ m() string }

func IsJ(v any) string {
	if j, ok := v.(J); ok {
		return j.m()
	}
	return "no J"
}

type hid interface {
	Name() string
	m() string
}
type inner2 struct{ hid }
type Outer2 struct{ inner2 }
type outer3 struct{ Outer }
type Outer4 struct{ outer3 }

func New2() Outer2 { return Outer2{inner2{V{"2"}}} }
func New4() Outer4 { return Outer4{outer3{New()}} }
