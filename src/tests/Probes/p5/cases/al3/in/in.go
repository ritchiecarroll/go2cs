package in

type Addr = struct{ S uint32 }
type Addr6 = struct {
	Union struct{ A [4]uint32 }
}
type Table = map[string]Addr
type List = []Addr
type Fn = func(Addr) uint32
type Num int

func (n Num) Twice() Num { return n * 2 }

type N = Num
type Any = interface{ Twice() Num }
type Ch = chan Addr
type Ptr = *Addr
type Arr = [3]Num

const Max = 5

type Holder struct {
	A Addr
	T Table
}

func Make(n uint32) Addr { return Addr{n} }
func Sum(l List) (s uint32) {
	for _, a := range l {
		s += a.S
	}
	return
}
