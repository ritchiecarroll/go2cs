package codec

import "fmt"

// Conn promotes the pointer methods of an UNEXPORTED embedded struct.
type Conn struct{ base }

type base struct{ N int }

func (b *base) Close()             { b.N++; fmt.Println("close", b.N) }
func (b *base) Log(s string)       { b.N++; fmt.Println("log", s, b.N) }
func (b *base) Flush() error       { b.N++; fmt.Println("flush", b.N); return nil }
func (b *base) Add(n int) int      { b.N += n; fmt.Println("add", b.N); return b.N }
func (b *base) Many(n ...int)      { b.N += len(n); fmt.Println("many", n, b.N) }
func (b *base) Run(done chan bool) { b.N++; fmt.Println("run", b.N); done <- true }

func (b *base) Send(s string, done chan bool) error {
	b.N++
	fmt.Println("send", s, b.N)
	done <- true
	return nil
}

// Pool has the hidden embed beside an array, and a type parameter.
type Pool[T any] struct {
	Items [2]T
	base
}
