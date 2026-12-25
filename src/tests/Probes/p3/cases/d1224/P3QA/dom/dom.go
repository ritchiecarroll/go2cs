package dom

type Ints []int
type Names []string
type Grid [][]int
type List[T any] []T
type Over Ints
type Bytes []byte

type Holder struct {
	A  Ints
	P  *Ints
	Ns [2]Names
}

var Global = Ints{1, 2, 3}

func (i *Ints) Add(n int) { *i = append(*i, n) }
func (i Ints) Sum() (s int) {
	for _, v := range i {
		s += v
	}
	return
}
func NewInts(vs ...int) *Ints { i := Ints(vs); return &i }
