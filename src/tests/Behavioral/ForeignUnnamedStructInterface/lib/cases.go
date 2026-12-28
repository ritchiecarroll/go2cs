package lib

// Box is what the fields of the unnamed structs below hold.
type Box struct{ N int }

func (b *Box) Add(n int) { b.N += n }
func (b *Box) Get() int  { return b.N }

var Cases = []struct {
	Box  Box
	Text string
	Arr  [2]int
}{{Box{1}, "a", [2]int{1, 2}}, {Box{2}, "b", [2]int{3, 4}}}

var One = struct {
	Box Box
	F   func()
}{Box: Box{5}}

type Held struct {
	Part struct {
		In Box
		M  map[string]int
	}
	Ptr *struct{ In Box }
}

func NewHeld() *Held {
	h := &Held{Ptr: &struct{ In Box }{Box{9}}}
	h.Part.In.N = 7
	return h
}
