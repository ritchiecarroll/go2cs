package main

import "fmt"

type Counter struct{ n int }

func (c Counter) Get() int     { return c.n }
func (c *Counter) Inc()        { c.n++ }
func (c Counter) Add(d int) int { return c.n + d }

type Getter interface{ Get() int }

type Wrapper struct {
	Counter
	tag string
}

type Named int

func (n Named) Double() Named { return n * 2 }

func main() {
	c := Counter{1}
	g := c.Get // value receiver: copy now
	inc := c.Inc
	inc()
	inc()
	fmt.Println(g(), c.Get(), c.n)
	// method expression
	fget := Counter.Get
	finc := (*Counter).Inc
	fadd := Counter.Add
	finc(&c)
	fmt.Println(fget(c), fadd(c, 10))
	// (*T).ValueMethod via method expression
	pget := (*Counter).Get
	fmt.Println(pget(&c))
	// method value from interface: binds dynamic value now
	var gi Getter = c
	ig := gi.Get
	c.n = 99
	fmt.Println(ig(), gi.Get())
	// interface method expression
	ie := Getter.Get
	fmt.Println(ie(Counter{7}))
	// promoted through embedding
	w := Wrapper{Counter{3}, "w"}
	wg := w.Get
	winc := w.Inc
	winc()
	fmt.Println(wg(), w.Get(), w.n)
	wexpr := Wrapper.Get
	fmt.Println(wexpr(w))
	// method value of pointer var, pointer later changed
	pc := &Counter{10}
	pg := pc.Get // copies *pc now
	pi := pc.Inc // binds pointer pc now
	pc = &Counter{20}
	pi()
	fmt.Println(pg(), pc.Get())
	// method value on named non-struct
	var nn Named = 4
	d := nn.Double
	nn = 100
	fmt.Println(d(), Named.Double(3))
	// method values in a slice, called later
	cs := []Counter{{1}, {2}, {3}}
	var fs []func() int
	for _, cv := range cs {
		fs = append(fs, cv.Get)
	}
	for i := range cs {
		cs[i].n = 0
	}
	for _, f := range fs {
		fmt.Print(f(), " ")
	}
	fmt.Println()
	// method value comparisons via nil func check
	var nf func() int
	fmt.Println(nf == nil, g != nil)
	// method value on nil pointer with value receiver panics at evaluation
	func() {
		defer func() { fmt.Println("recovered:", recover() != nil) }()
		var np *Counter
		f := np.Get
		fmt.Println("not reached", f)
	}()
	// pointer method value on nil pointer: no panic until call deref
	func() {
		defer func() { fmt.Println("recovered2:", recover() != nil) }()
		var np *Counter
		f := np.Inc
		fmt.Println("bound ok")
		f()
	}()
}
