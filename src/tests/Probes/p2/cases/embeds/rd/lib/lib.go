package lib

type I interface {
	Name() string
	m() string
}
type J interface{ m() string }
type V struct{ N string }

func (v V) Name() string { return v.N }
func (v V) m() string    { return v.N + ".m" }

type hidden interface {
	Name() string
	m() string
}
type onlyM interface{ m() string }
type alias = I

// The embed itself is an interface no other package can name.
type Wrap struct{ hidden }
type WrapOwn struct{ hidden }

func (WrapOwn) Name() string { return "WrapOwn" }

type WrapAlias struct{ alias }
type WrapTwo struct {
	onlyM
	named
}
type named struct{ n string }

func (n *named) Name() string { return n.n }

type WrapGen[T any] struct {
	hidden
	V T
}
type kept[T any] interface {
	Name() string
	m() string
	keep(T) T
}
type WrapKept[T any] struct{ kept[T] }
type keeper struct{ V }

func (keeper) keep(n int) int { return n + 1 }

type Below struct{ *Wrap }

func NewWrap() Wrap              { return Wrap{V{"wrap"}} }
func NewWrapOwn() WrapOwn        { return WrapOwn{V{"own"}} }
func NewWrapAlias() WrapAlias    { return WrapAlias{V{"alias"}} }
func NewWrapTwo() WrapTwo        { return WrapTwo{V{"two"}, named{"nn"}} }
func NewWrapGen() WrapGen[int]   { return WrapGen[int]{V{"gen"}, 1} }
func NewWrapKept() WrapKept[int] { return WrapKept[int]{keeper{V{"kept"}}} }
func NewBelow() Below            { w := NewWrap(); return Below{&w} }

func Is(v any) string {
	r := "noI"
	if i, ok := v.(I); ok {
		r = i.Name() + " " + i.m()
	}
	if j, ok := v.(J); ok {
		return r + " " + j.m()
	}
	return r + " noJ"
}
func Call(is ...I) string {
	s := ""
	for _, i := range is {
		s += " " + i.Name() + "/" + i.m()
	}
	return s
}
func CallJ(js ...J) string {
	s := ""
	for _, j := range js {
		s += " " + j.m()
	}
	return s
}
func F[X I](x X) string { return x.Name() + ":" + x.m() }
