package main

import "fmt"

const N = 3

type feed chan [2]int
type feed2 chan [2]int
type nf chan [N]int
type nn chan [N][N + 1]string
type arrT [2]int
type af chan arrT
type sfe struct{ a [N]int }
type sf chan sfe
type pf chan *[N]int
type ff chan [2]func() int
type cf chan [2]chan [3]int
type ef = feed
type wrap struct{ feed }

func (f feed) next() [2]int { return <-f }
func (f nf) drain() (n int) {
	for v := range f {
		n += len(v)
	}
	return n + len(<-f)
}

func newOf[C ~chan E, E any]() C { return make(C, 1) }

func main() {
	f2 := make(feed2)
	close(f2)
	v := <-f2
	v[1] = 1
	fmt.Println(v)
	n := make(nf, 2)
	n <- [3]int{1}
	close(n)
	fmt.Println(n.drain())
	m := make(nn)
	close(m)
	w := <-m
	w[2][3] = "x"
	fmt.Printf("%q\n", w)
	a := make(af)
	close(a)
	x := <-a
	x[1] = 1
	s := make(sf)
	close(s)
	y := <-s
	y.a[2] = 2
	p := make(pf)
	close(p)
	z := make(ff)
	close(z)
	c := make(cf)
	close(c)
	e := make(ef)
	close(e)
	fmt.Println(x, y, <-p == nil, (<-z)[1] == nil, (<-c)[1] == nil, e.next(), wrap{e}.next())
	type local chan [4]int
	l := make(local)
	close(l)
	lv := <-l
	lv[3] = 3
	fmt.Println(lv)
	func() {
		defer func() { fmt.Println("rec", recover()) }()
		type inner chan [2]local
		i := make(inner)
		close(i)
		fmt.Println(len(<-i))
	}()
	var ro <-chan [2]int = e
	so := (chan<- [2]int)(make(chan [2]int, 1))
	so <- [2]int{4, 5}
	q, ok := <-ro
	fmt.Println(q, ok, len(so))
	k := newOf[feed]()
	close(k)
	fmt.Println(<-k)
	for i := range 2 {
		c := make(chan [2]int)
		go func() { close(c) }()
		r := <-c
		r[i]++
		fmt.Println(r)
	}
	var iface any = e
	switch t := iface.(type) {
	case feed:
		fmt.Println("feed", <-t)
	}
	if t, ok := iface.(chan [2]int); !ok {
		fmt.Println(t == nil)
	}
	if t, ok := any((chan [2]int)(e)).(chan [2]int); ok {
		fmt.Println(<-t)
	}
	chs := map[string]feed{"a": make(feed, 1)}
	close(chs["a"])
	fmt.Println(<-chs["a"])
	arr := [2]feed{make(feed), make(feed)}
	close(arr[1])
	select {
	case v := <-arr[0]:
		fmt.Println("0", v)
	case v := <-arr[1]:
		v[1]++
		fmt.Println("1", v)
	}
}
