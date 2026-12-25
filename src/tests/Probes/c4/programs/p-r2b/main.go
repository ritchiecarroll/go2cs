package main

import (
	"fmt"
	"sync"
	"time"
)

type pair [2]int
type feed chan [2]int
type rfeed <-chan [2]int
type nfeed chan pair
type deepf chan [2][3]string
type holder struct{ at [2]int }
type hub struct {
	c   chan [2]int
	in  chan<- [2]int
	out <-chan [2]int
	f   feed
}
type alias = chan [2]int

func mk[T any]() chan [2]T      { return make(chan [2]T) }
func shut[C ~chan E, E any](c C) E { close(c); return <-c }
func w(v [2]int) [2]int         { v[1]++; return v }

func main() {
	h := hub{c: make(chan [2]int), f: make(feed, 1)}
	h.in, h.out = h.c, h.c
	close(h.in)
	fmt.Println(w(<-h.out), w(<-h.c), <-h.c == [2]int{})
	h.f <- [2]int{1, 1}
	close(h.f)
	fmt.Println(w(<-h.f), w(<-h.f))
	cs := []chan [2]int{make(chan [2]int), make(alias, 2)}
	for _, c := range cs {
		close(c)
		fmt.Println(w(<-c), w(<-c))
	}
	m := map[string]chan [2]int{"a": make(chan [2]int)}
	close(m["a"])
	fmt.Println(w(<-m["a"]))
	r := rfeed(cs[0])
	fmt.Println(w(<-r), w(<-feed(cs[0])))
	n := make(nfeed)
	close(n)
	x := <-n
	x[1] = 4
	fmt.Println(x)
	d := make(deepf)
	close(d)
	dv := <-d
	dv[1][2] = "z"
	fmt.Printf("%q\n", dv)
	g := make(chan [2]string)
	close(g)
	gv := <-g
	gv[1] = "g"
	fmt.Printf("%q\n", gv)
	k := mk[string]()
	close(k)
	kv := <-k
	kv[0] = "k"
	fmt.Printf("%q %v\n", kv, mk[int]() == nil)
	ga := make(chan [2]int)
	close(ga)
	fmt.Println(w(<-ga))
	fmt.Println(shut(make(chan [2]int)), shut(make(feed)), shut(make(chan int)), shut(make(chan pair)))

	c1 := make(chan [2][]int)
	close(c1)
	v1 := <-c1
	v1[1] = append(v1[1], 5)
	c2 := make(chan [2][][3]int)
	close(c2)
	v2 := <-c2
	v2[1] = append(v2[1], [3]int{1})
	c3 := make(chan [2]*[3]int)
	close(c3)
	v3 := <-c3
	c4 := make(chan [2]chan [3]int)
	close(c4)
	v4 := <-c4
	v4[1] = make(chan [3]int)
	close(v4[1])
	y := <-v4[1]
	y[2] = 1
	fmt.Println(v1, v2, v3[1] == nil, v4[0] == nil, y)
	c5 := make(chan [2]map[string][3]int)
	close(c5)
	v5 := <-c5
	v5[0] = map[string][3]int{}
	fmt.Println(v5, len(v5[0]["q"]))
	c6 := make(chan [2]any)
	close(c6)
	c7 := make(chan [2]string)
	close(c7)
	c8 := make(chan [2]func())
	close(c8)
	c9 := make(chan [0]int)
	close(c9)
	c10 := make(chan [2]struct{})
	close(c10)
	c11 := make(chan [2]pair)
	close(c11)
	v11 := <-c11
	v11[1][1] = 1
	c12 := make(chan [1]holder)
	close(c12)
	v12 := <-c12
	v12[0].at[1] = 1
	c13 := make(chan [2]error)
	close(c13)
	fmt.Println(<-c6, fmt.Sprintf("%q", <-c7), len(<-c8), <-c9, <-c10, v11, v12, <-c13)
	c14 := make(chan struct {
		a [2]int
		b [2][2]string
	})
	close(c14)
	v14 := <-c14
	v14.b[1][1] = "s"
	fmt.Println(v14)
	c15 := make(chan []([2]int))
	c16 := make(chan map[string][2]int)
	close(c15)
	close(c16)
	fmt.Println(<-c15 == nil, len((<-c16)["x"]))
	c17 := make(chan (<-chan [2]int), 1)
	c17 <- h.c
	fmt.Println(w(<-<-c17))

	// woken receivers in many forms
	late := make(chan [2]int)
	tick := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	sum := 0
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var v [2]int
			switch i % 4 {
			case 0:
				v = <-late
			case 1:
				v, _ = <-late
			case 2:
				select {
				case v = <-late:
				case <-tick:
				}
			case 3:
				select {
				case v, _ = <-late:
				case <-time.After(20 * time.Second):
				}
			}
			v[1]++
			mu.Lock()
			sum += v[1] + len(v)
			mu.Unlock()
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(late)
	wg.Wait()
	fmt.Println(sum)
	var arr [3][2]int
	i := 0
	select {
	case arr[i] = <-late:
	}
	arr[0][1] = 2
	ps := &holder{}
	ps.at = <-late
	ps.at[0] = 3
	fmt.Println(arr, *ps, [][2]int{<-late, w(<-late)}, any(<-late) == any([2]int{}))
	switch v := any(<-late).(type) {
	case [3]int:
		fmt.Println("3", v)
	case [2]int:
		fmt.Println("2", v)
	}
	mk2 := map[[2]int]string{{}: "zero"}
	fmt.Println(mk2[<-late])
	fmt.Printf("%T %v %+v\n", <-late, <-late, holder{<-late})
	bc := make(chan [2]int, 3)
	src := [2]int{1, 2}
	bc <- src
	src[0] = 9
	close(bc)
	for v := range bc {
		v[0]++
		fmt.Println(v, src)
	}
	func() {
		defer func() { fmt.Println(recover()) }()
		bc <- src
	}()
}
