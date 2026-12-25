package lib

type Namer interface{ Name() string }

type Sizer interface{ Size() int }

type NS interface {
	Namer
	Sizer
}

type Both interface {
	Name() string
	Extra() int
}

type Hidden interface {
	Name() string
	hidden() int
}

type N struct{ S string }

func (n N) Name() string { return n.S }

type Sz int

func (s Sz) Size() int { return int(s) }

type NSv struct {
	S string
	Z int
}

func (v NSv) Name() string { return v.S }
func (v NSv) Size() int    { return v.Z }

type B struct {
	S string
	E int
}

func (b B) Name() string { return b.S }
func (b B) Extra() int   { return b.E }

type H struct {
	S string
	V int
}

func (h H) Name() string { return h.S }
func (h H) hidden() int  { return h.V }

func UseHidden(h Hidden) int { return h.hidden() }

type App struct {
	Namer
	Tag string
}

type PApp struct {
	Namer
	Sizer
}

type HApp struct{ Hidden }

type hid struct{ Namer }

type Pub struct{ hid }

func NewPub(s string) Pub { return Pub{hid{N{s}}} }
