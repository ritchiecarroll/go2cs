package main

import "fmt"

type S struct {
	arr [2]int
}

type F interface{ M() int }
type N [2]int

func (n N) M() int { return n[0] }

type G[T any] interface{ Get() T }
type GN [2]int

func (g GN) Get() int { return g[0] }

func mk() [2]int { return [2]int{1, 2} }

func conv[T any](t T) any { return any(t) }

func ret(a [2]int) any { return any(a) }

func show(xs ...any) {
	for _, x := range xs {
		fmt.Print(x, " ")
	}
	fmt.Println()
}

func main() {
	arrs := [][2]int{{1, 2}}
	s := S{[2]int{1, 2}}
	m := map[string][2]int{"k": {1, 2}}
	a := [2]int{1, 2}
	gn := GN{1, 2}
	n := N{1, 2}
	ps := &s

	i1 := any(arrs[0])
	i2 := any(s.arr)
	i3 := any(m["k"])
	i4 := any(s)
	i5 := G[int](gn)
	i6 := any(mk())
	i7 := conv(a)
	i8 := ret(a)
	i9 := []any{any(a)}
	ch := make(chan any, 1)
	ch <- any(a)
	i10 := map[string]any{"a": any(a)}
	i11 := any(ps.arr)
	i12 := any(*ps)
	i13 := any(any(a))
	i14 := any(F(n))
	i15 := (any)(a)
	i16 := interface{ M() int }(n)
	var i17 F
	i17 = F(n)
	i18 := any(N(a))
	i19 := any(([2]int)(n))

	arrs[0][0] = 90
	s.arr[0] = 91
	a[0] = 92
	gn[0] = 93
	n[0] = 94
	show(i1, i2, i3, i4, i5.Get(), i6, i7, i8, i9, <-ch, i10, i11, i12, i13, i14, i15, i16, i17, i18, i19)

	// defer and go keep the clone; a literal's body is an ordinary call
	b := [2]int{1, 2}
	defer fmt.Println("deferred", b)
	defer func() { fmt.Println("in literal", b) }()
	done := make(chan bool)
	go func() { fmt.Println("go literal", b); done <- true }()
	<-done
	b[0] = 40
	p := fmt.Println
	p("value", b)
	fmt.Println("len", len(b), cap(b), b, [2]int(b), b[:], &b, s, ps, m, arrs)
	fmt.Print(b, "\n")
	_ = fmt.Sprint(b)
	_ = fmt.Appendln(nil, b)
}
