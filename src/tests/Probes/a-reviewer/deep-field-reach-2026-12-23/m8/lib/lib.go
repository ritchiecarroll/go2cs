package lib

type Namer interface{ Name() string }

type Tri interface {
	A() string
	B() string
	C() string
}

type namer = Namer

type hid interface{ Hid() string }

type N struct{ S string }

func (n N) Name() string { return "N:" + n.S }

type T3 struct{ S string }

func (t T3) A() string { return "A:" + t.S }
func (t T3) B() string { return "B:" + t.S }
func (t T3) C() string { return "C:" + t.S }

type H struct{}

func (H) Hid() string { return "hid" }

type E struct{ M string }

func (e E) Error() string { return "E:" + e.M }

type B struct{ error }

func NewB(m string) B { return B{E{m}} }

type Bn struct{ namer }

func NewBn(s string) Bn { return Bn{N{s}} }

type Bh struct{ hid }

func NewBh() Bh { return Bh{H{}} }

func UseHid(h interface{ Hid() string }) string { return h.Hid() }

type mid struct{ Namer }
type Box struct{ mid }

func NewBox(s string) Box { return Box{mid{N{s}}} }

type midp struct{ Namer }
type BoxP struct{ *midp }

func NewBoxP(s string) BoxP { return BoxP{&midp{N{s}}} }

type Direct struct{ Tri }

func NewDirect(s string) *Direct { return &Direct{T3{s}} }

type midG[T any] struct {
	Namer
	V T
}
type BoxG[T any] struct{ midG[T] }

func NewBoxG[T any](s string, v T) BoxG[T] { return BoxG[T]{midG[T]{N{s}, v}} }

type Wide struct {
	Namer
	error
}

func NewWide(s string) Wide { return Wide{N{s}, E{s}} }

type hidTri struct{ Tri }
type BoxT struct{ hidTri }

func NewBoxT(s string) BoxT { return BoxT{hidTri{T3{s}}} }
