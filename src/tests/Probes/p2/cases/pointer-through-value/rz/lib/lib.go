package lib

var Marks string

type Val struct{ N string }

func (v Val) seal(n int) string { return v.N + ".seal" + string(rune(48+n)) }
func (v Val) mark()             {}
func (v Val) Name() string      { return v.N + ".Name" }

type T struct{ N string }

func (T) mark() {}

type U struct{ N string }

func (u U) mark() { Marks += u.N + " " }

type W struct{ N string }

func (u *W) mark() { Marks += u.N + "* " }

type R struct{ N string }

func (u R) seal(n int) string { return u.N + ".own" + string(rune(48+n)) }

type S interface{ seal(n int) string }
type M interface{ mark() }
type N interface{ Name() string }
type C interface {
	seal(n int) string
	mark()
}
type D interface {
	C
	Name() string
}

func NewS(n string) S { return Val{n} }
func NewM(n string) M { return Val{n} }
func NewD(n string) D { return Val{n} }

func Is(v any) string {
	r := ""
	Marks = ""
	if x, ok := v.(C); ok {
		x.mark()
		r += " C," + x.seal(3)
	}
	if x, ok := v.(D); ok {
		x.mark()
		r += " D," + x.seal(3) + x.Name()
	}
	if x, ok := v.(S); ok {
		r += " S," + x.seal(3)
	}
	if x, ok := v.(M); ok {
		x.mark()
		r += " M"
	}
	return r + " | " + Marks
}
