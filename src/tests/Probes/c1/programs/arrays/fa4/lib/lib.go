package lib

type Base [4]byte
type Key Base
type Arr[T any] [2]T
type Ptrs [2]*int
type Funcs [2]func() int
type Anys [2]any
type Maps [2]map[string]int
type Strs [2]string
type hidden struct{ N int }
type Hid [2]hidden
type Meth [2]int

func (m Meth) Len() int { return 77 }
func (m *Meth) Slice()  { m[0]++ }
func MakeHid(n int) Hid { return Hid{{n}, {n + 1}} }

type Chans [2]chan int
type Empty [0]int
type Structs [2]struct{ A int }
