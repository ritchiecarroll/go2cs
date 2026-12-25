package lib

type Key [4]byte
type Grid [2][2]int
type Pair[T any] [2]T
type Names [3]string
type Chain Key
type Ptrs [2]*int

func (k Key) Sum() (n int) {
	for _, b := range k {
		n += int(b)
	}
	return
}
func (k *Key) Set(i int, b byte) { k[i] = b }
func Make(b byte) Key            { return Key{b, b + 1, b + 2, b + 3} }
func (c Chain) First() byte      { return c[0] }
