// Guards the arguments a method's forwarder passes its body when a parameter is a directional channel.
//
// A method in the suffix form has its body in the package class and a Go-named forwarder in its holder
// (package_info.cs). The forwarder reads its arguments from the parameter list the converter wrote, where a
// channel's direction is a comment: `channel/*<-*/<T>` for chan<- T, `/*<-*/channel<T>` for <-chan T. The
// comment's `<` was read as a bracket, so the parameter after the channel was swallowed and the forwarder
// called the body one argument short (CS7036, go-redis's pool and moby/spdystream).
//
// Each method shares its name with a function, so Pool's methods take the suffix form. Drain and Notify put
// a receive-only and a send-only channel before another parameter, Merge nests a send-only channel in a map
// type before another parameter, and Last has its channel in the last position, the shape that always held.
package main

import "fmt"

type Pool struct{ name string }

func Drain() string  { return "Drain()" }
func Notify() string { return "Notify()" }
func Merge() string  { return "Merge()" }
func Last() string   { return "Last()" }

func (p *Pool) Drain(done <-chan struct{}, deadline int) string {
	n := 0

	for range done {
		n++
	}

	return fmt.Sprintf("%s drained %d by %d", p.name, n, deadline)
}

func (p *Pool) Notify(c chan<- string, timeout int) {
	c <- fmt.Sprintf("%s notified within %d", p.name, timeout)
}

func (p Pool) Merge(m map[string]chan<- int, n int) int {
	for _, c := range m {
		c <- n
	}

	return len(m) * n
}

func (p Pool) Last(n int, c chan<- int) string {
	c <- n * 2
	return fmt.Sprintf("%s sent %d", p.name, n*2)
}

func main() {
	p := &Pool{name: "pool"}

	done := make(chan struct{}, 3)
	done <- struct{}{}
	done <- struct{}{}
	close(done)
	fmt.Println(p.Drain(done, 7))

	notes := make(chan string, 1)
	p.Notify(notes, 30)
	fmt.Println(<-notes)

	a, b := make(chan int, 1), make(chan int, 1)
	fmt.Println(p.Merge(map[string]chan<- int{"a": a, "b": b}, 5), <-a, <-b)

	last := make(chan int, 1)
	fmt.Println(p.Last(4, last), <-last)

	fmt.Println(Drain(), Notify(), Merge(), Last())
}
