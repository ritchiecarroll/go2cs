package lib

type Names chan string
type Raw chan int
type Sink chan<- string
type Box[T any] chan T
type List []int
type Table map[string]int
type Rec struct{ C Raw }
type Maker func(n int) Raw

func NewRaw(n int) Raw  { return make(Raw, n) }
func Push(r Raw, v int) { r <- v }
func (r Raw) Pop() int  { return <-r }
func (r Raw) Size() int { return len(r) }
func Fill(n Names, vs ...string) {
	for _, v := range vs {
		n <- v
	}
}
