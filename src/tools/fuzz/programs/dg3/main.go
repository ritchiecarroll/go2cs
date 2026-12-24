package main

import (
	"fmt"
	"os"

	"go.uber.org/dig"
)

type Hash func([]byte) [32]byte
type Handler = func(<-chan int, [4]byte) error

type mod struct{ n int }

func (m *mod) Sum() func([]byte) [32]byte             { return func(b []byte) [32]byte { return [32]byte{byte(m.n), byte(len(b))} } }
func (m mod) Ticks() <-chan int                       { return make(chan int, m.n) }
func (m *mod) Use(c <-chan int, h func([]byte) [32]byte) { fmt.Printf("use %d %d\n", cap(c), h([]byte("ab"))[1]) }

type In struct {
	dig.In
	Hs   []Handler `group:"h"`
	Sig  chan<- os.Signal
	Key  func([4]byte) *[2]int `optional:"true"`
	None func([5]byte)         `optional:"true"`
}

type Out struct {
	dig.Out
	H Handler `group:"h"`
	K func([4]byte) *[2]int
}

func main() {
	c := dig.New()
	m := &mod{7}
	for i, f := range []any{
		m.Sum, m.Ticks,
		func() chan<- os.Signal { return make(chan os.Signal, 3) },
		func(t <-chan int) Out {
			return Out{H: func(c <-chan int, k [4]byte) error { return fmt.Errorf("h %d %d %d", cap(c), cap(t), k[3]) }, K: func(k [4]byte) *[2]int { return &[2]int{int(k[0]), 1} }}
		},
		func(h func([]byte) [32]byte) Hash { return h },
		func() func() ([3]int, <-chan string) { return func() ([3]int, <-chan string) { return [3]int{1, 2, 3}, nil } },
		func() func(func([2]int) chan<- bool) string { return func(f func([2]int) chan<- bool) string { return fmt.Sprintf("%T %d", f, cap(f([2]int{0, 5}))) } },
	} {
		fmt.Println(i, c.Provide(f))
	}
	fmt.Println(c.Invoke(m.Use))
	fmt.Println(c.Invoke(func(c <-chan int, h Hash) { fmt.Printf("literal %d %d\n", cap(c), h(nil)[0]) }))
	fmt.Println(c.Invoke(func(in In) error {
		fmt.Println(len(in.Hs), in.Hs[0](make(chan int, 2), [4]byte{3: 9}), cap(in.Sig), *in.Key([4]byte{8}), in.None == nil)
		return nil
	}))
	fmt.Println(c.Invoke(func(f func() ([3]int, <-chan string), g func(func([2]int) chan<- bool) string) {
		a, s := f()
		fmt.Println(a, s == nil, g(func(k [2]int) chan<- bool { return make(chan bool, k[1]) }))
	}))
	fmt.Println(c.Invoke(func(f func([5]byte)) {}))
	fmt.Println(c.Invoke(func(chan int) {}))
	fmt.Println(c.Invoke(func(chan<- int) {}) != nil, c.Invoke(func(func([]byte) [16]byte) {}) != nil)
	s := c.Scope("child")
	fmt.Println(s.Decorate(func(c <-chan int) <-chan int { return make(chan int, cap(c)+1) }), s.Invoke(func(c <-chan int) { fmt.Println("decorated", cap(c)) }))
}
