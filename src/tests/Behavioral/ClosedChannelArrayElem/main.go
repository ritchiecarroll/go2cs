// ClosedChannelArrayElem guards the value a receive from a closed, drained channel yields when the element is an array:
// Go's zero `[2]int` has length 2. golib's `array<T>` carries its length in the constructed instance, and the channel
// answered C#'s `default`, an array of length 0: it printed as `[]`, compared unequal to a zero `[2]int`, and the first
// write into it panicked. The channel's core now keeps the element's lengths `make` gives it, so every way to receive
// builds the right zero, whatever direction the channel value was narrowed to since.
package main

import (
	"fmt"
	"reflect"
	"sync"
)

type pair [2]int

type holder struct{ at [2]int }

type feed chan [2]int

func closed() chan [2]int {
	c := make(chan [2]int)
	close(c)
	return c
}

// Receive-only and generic parameters: the lengths are not in either type.
func take(c <-chan [2]int) [2]int { return <-c }

func recv[T any](c chan T) (T, bool) {
	v, ok := <-c
	return v, ok
}

func drain[T any](c <-chan T) (all []T) {
	for i := 0; i < 3; i++ {
		all = append(all, <-c)
	}
	return all
}

func main() {
	// Each form of a receive.
	c := closed()
	v := <-c
	fmt.Println(v, len(v), v == [2]int{})
	v[1] = 5
	w, ok := <-c
	fmt.Println(v, w, ok)
	w[0]++
	fmt.Println(w, <-c)
	if x, ok := <-c; !ok {
		x[0], x[1] = 1, 2
		fmt.Println(x)
	}
	var kept [2]int = [2]int{8, 9}
	kept = <-c
	kept[1]++
	kept, ok = <-c
	fmt.Println(kept, ok)

	// select, with and without ok, alone and beside another case.
	never := make(chan [2]int)
	select {
	case x := <-c:
		x[1] = 3
		fmt.Println("select", x)
	}
	select {
	case x, ok := <-c:
		x[0] = 4
		fmt.Println("select", x, ok)
	case <-never:
	}
	select {
	case x, ok := <-c:
		x[0] = 6
		fmt.Println("select", x, ok)
	default:
		fmt.Println("default")
	}
	table := map[string][2]int{}
	select {
	case table["k"] = <-c:
		fmt.Println(table, len(table["k"]))
	}

	// Buffered values drain first, then the zero; range stops before it.
	b := make(chan [2]int, 2)
	b <- [2]int{1, 2}
	b <- [2]int{3, 4}
	close(b)
	fmt.Println(<-b, <-b, <-b, cap(b))
	for x := range b {
		fmt.Println("not reached", x)
	}

	// A receiver already waiting when the channel closes, receiving and selecting.
	late, other := make(chan [2]int), make(chan [2]int)
	results := make([][2]int, 3)
	var ready, done sync.WaitGroup
	ready.Add(3)
	done.Add(3)
	go func() {
		defer done.Done()
		ready.Done()
		results[0] = <-late
		results[0][0]++
	}()
	go func() {
		defer done.Done()
		ready.Done()
		select {
		case x := <-late:
			x[1]++
			results[1] = x
		case <-other:
		}
	}()
	go func() {
		defer done.Done()
		ready.Done()
		x, ok := <-late
		x[1] += len(x)
		results[2] = x
		fmt.Println("woken", ok)
	}()
	ready.Wait()
	close(late)
	done.Wait()
	fmt.Println(results)

	// Through another channel type, a defined channel type, a parameter and a generic function.
	fmt.Println(take(c), drain(c))
	g, ok := recv(c)
	g[1] = 7
	fmt.Println(g, ok)
	f := make(feed)
	close(f)
	fmt.Println(<-f)
	r := reflect.ValueOf(c)
	z, ok := r.Recv()
	fmt.Println(z.Len(), z.Interface(), ok)
	m := reflect.MakeChan(reflect.TypeOf(c), 0)
	m.Close()
	z, ok = m.Recv()
	fmt.Println(z.Len(), z.Interface(), ok)
	z, ok = m.TryRecv()
	fmt.Println(z.Len(), z.Interface(), ok)
	chosen, z, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: m}})
	fmt.Println(chosen, z.Len(), z.Interface(), ok, z.Type(), z.Type().Len(), m.Type())
	sent := make(chan [2]int, 1)
	sent <- [2]int{1, 2}
	z, ok = reflect.ValueOf(sent).Recv()
	fmt.Println(z.Interface(), ok, z.Type(), z.Type().Len())
	mc := m.Interface().(chan [2]int)
	fmt.Println(<-mc)

	// Elements further in, and the element types that were already right.
	n := make(chan [2][3]string)
	close(n)
	deep := <-n
	deep[1][2] = "x"
	fmt.Printf("%q\n", deep)
	h := make(chan [2]holder)
	close(h)
	hs := <-h
	hs[1].at[0] = 1
	fmt.Println(hs)
	p, s, ptr := make(chan pair), make(chan holder), make(chan *[2]int)
	close(p)
	close(s)
	close(ptr)
	fmt.Println(<-p, <-s, <-ptr == nil)
}
