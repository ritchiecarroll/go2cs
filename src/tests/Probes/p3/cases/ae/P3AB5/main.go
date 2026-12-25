package main

import "fmt"

type Fns []func() int
type Gs []func() float64
type Ss []func() string
type Bs []func() byte

func main() {
	var fns Fns
	fns = append(fns, func() int { return 1 }, func() int { x := 2; return x }, nil)
	fns = append(fns, func() int {
		if len(fns) > 2 {
			return 3
		}
		return 4
	})
	fmt.Println(fns[0](), fns[1](), fns[2] == nil, fns[3](), len(fns))
	var gs Gs
	gs = append(gs, func() float64 { return 1 }, func() float64 { return 1.5 })
	fmt.Println(gs[0](), gs[1]())
	var ss Ss
	ss = append(ss, func() string { return "a" }, func() string { return "" })
	fmt.Printf("%q %q %T\n", ss[0](), ss[1](), ss[0])
	var bs Bs
	bs = append(bs, func() byte { return 'a' }, func() byte { return 1 + 2 })
	fmt.Printf("%v %v %T %T\n", bs[0](), bs[1](), bs[0], bs[0]())
	fmt.Printf("%T %T\n", fns[0], gs[0])
}
