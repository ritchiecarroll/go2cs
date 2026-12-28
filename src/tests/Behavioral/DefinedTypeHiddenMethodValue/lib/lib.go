// Package lib has structs that hide an interface below an unexported field, and one defined over such a struct.
package lib

type decoderI interface {
	Decode() string
	Add(n int, more ...int) int
}
type impl struct{ n string }

func (i impl) Decode() string { return "impl " + i.n }
func (i impl) Add(n int, more ...int) int {
	for _, m := range more {
		n += m
	}
	return n
}

type holder struct{ decoderI }

type Handle struct{ holder }

func NewHandle(n string) Handle { return Handle{holder{impl{n}}} }

type LH Handle

func NewLH(n string) LH { return LH(NewHandle(n)) }

type Direct struct{ decoderI }

func NewDirect(n string) Direct { return Direct{impl{n}} }
