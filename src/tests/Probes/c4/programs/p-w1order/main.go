package main

import "fmt"

type S struct{ g int }

func (s *S) poke() int { s.g++; return 0 }

type key struct {
	n int
	s string
}
type L struct{ a, b int }

func vf(xs ...int) []int { xs[0] = 99; return xs }

var kept []int

func vkeep(xs ...int)       { kept = xs; kept[0] = 77 }
func vapp(xs ...int) []int  { return append(xs[:1], 55) }
func vcopy(xs ...int)       { copy(xs, []int{44, 45}) }
func vwrite(xs ...int)      { xs[0] = 33 }
func vcap(xs ...int) func() { return func() { xs[0] = 22 } }

type In struct{ A [2]int }
type Out struct {
	In
	n int
}
type Out2 struct{ F In }
type Dp struct{ *Out }

func ExpRec() any { return recover() }
func expRec() any { return recover() }
func inner() any  { return ExpRec() }

func main() {
	s := &S{1}
	m := map[key]int{{1, "a"}: 10, {2, "a"}: 20}
	fmt.Println("mapkey", m[key{s.g, "a"}]+s.poke())
	l := L{1, 2}
	set := func() int { l.a = 9; return 1 }
	fmt.Println("println", l, set())
	mm := map[int]int{1: 10, 2: 20}
	k := 1
	setK := func() int { k = 2; return 0 }
	fmt.Println("capkey", mm[k]+setK())

	x := []int{1, 2, 3}
	r := vf(x...)
	fmt.Println("vf", x, r)
	x = []int{1, 2, 3}
	vkeep(x...)
	fmt.Println("vkeep", x, kept)
	x = []int{1, 2, 3}
	fmt.Println("vapp", vapp(x...), x)
	x = []int{1, 2, 3}
	vcopy(x...)
	fmt.Println("vcopy", x)
	x = []int{1, 2, 3}
	vwrite(x...)
	fmt.Println("vwrite", x)
	x = []int{1, 2, 3}
	vcap(x...)()
	fmt.Println("vcap", x)

	o := Out{In{[2]int{1, 2}}, 3}
	p := o
	p.A[0] = 9
	fmt.Println("embarr", o, p)
	o2 := Out2{In{[2]int{1, 2}}}
	p2 := o2
	p2.F.A[0] = 9
	fmt.Println("fldarr", o2, p2)
	arr := []Out{o}
	cp := arr[0]
	cp.In.A[1] = 8
	fmt.Println("elem", arr, cp)
	func(q Out) { q.A[0] = 5 }(o)
	fmt.Println("param", o)
	dd := Dp{&o}
	c3 := *dd.Out
	c3.A[1] = 6
	fmt.Println("deref", o, c3)
	ch := make(chan Out, 1)
	ch <- o
	o.A[0] = 70
	fmt.Println("chan", <-ch)
	var a any = o
	o.A[0] = 71
	fmt.Println("iface", a)

	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() {
			defer func() { fmt.Println("viaExp", ExpRec()) }()
			panic("p1")
		}()
	}()
	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() {
			defer func() { fmt.Println("viaunexp", expRec()) }()
			panic("p2")
		}()
	}()
	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() {
			defer ExpRec()
			panic("p3")
		}()
	}()
}
