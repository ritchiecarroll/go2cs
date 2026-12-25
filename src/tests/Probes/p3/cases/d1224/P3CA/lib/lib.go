package lib

type Names chan string
type Raw chan int
type Events Raw
type Sink chan<- string
type Sink2 Sink
type Box[T any] chan T
type IntBox Box[int]

func NewEvents(n int) Events { return make(Events, n) }
func Push(e Events, v int)   { e <- v }
func (e Events) Pop() int    { return <-e }
func (e Events) Size() int   { return len(e) }
func (r Raw) Pop() int       { return <-r + 100 }
