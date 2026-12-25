// Review probe: a `:=` or a blank `=` whose later right side reaches the first target by a road other than its name.
package main

import "fmt"

type node struct {
	val int
	arr [2]int
}

func (n *node) inc() int { n.val++; return n.val }

func (n *node) String() string { return fmt.Sprint("node", n.val) }

type wrap struct{ *node }

type holder struct{ p *int }

var G = 100

// A later right side that panics leaves the first target as it was.
func idx() (x int) {
	defer func() { recover() }()
	x = 1
	var s []int
	x, y := 7, s[3]
	_ = y
	return
}

func div(zero int) (x int) {
	defer func() { recover() }()
	x = 1
	x, y := 7, 10/zero
	_ = y
	return
}

func assert(i any) (x int) {
	defer func() { recover() }()
	x = 1
	x, y := 7, i.(string)
	_ = y
	return
}

func arrIdx(i int) (x int) {
	defer func() { recover() }()
	var a [2]int
	x = 1
	x, y := 7, a[i]
	_ = y
	return
}

func nilDeref(p *int) (x int) {
	defer func() { recover() }()
	x = 1
	x, y := 7, *p
	_ = y
	return
}

func globals(zero int, i any) {
	func() {
		defer func() { recover() }()
		var s []int
		G, _ = 7, s[3]
	}()
	fmt.Print(G, " ")
	func() {
		defer func() { recover() }()
		G, _ = 8, 10/zero
	}()
	fmt.Print(G, " ")
	func() {
		defer func() { recover() }()
		G, _ = 9, i.(string)
	}()
	fmt.Println(G)
}

func captured(zero int) int {
	x := 1
	func() {
		defer func() { recover() }()
		x, _ = 7, 10/zero
	}()
	return x
}

func arrayOf[A ~[3]byte](a, b A) string {
	v := a[:]
	a, s := b, string(v)
	return string(a[:]) + s
}

func elemOf[A ~[3]byte](a, b A) string {
	p := &a[1]
	a, c := b, *p
	return string(a[:]) + string(c)
}

func text[S ~[]byte | ~string](view S, x *[2]byte) string {
	old := *x
	*x, _ = [2]byte{'c', 'd'}, old
	return string(view)
}

func main() {
	fmt.Println("01", idx(), div(0), assert(5), arrIdx(2), nilDeref(nil), captured(0))
	fmt.Print("02 ")
	globals(0, 5)
	{
		x := [2]int{1, 2}
		s := x[:]
		x, a := [2]int{7, 7}, [2]int(s)
		fmt.Println("03", x, a)
	}
	{
		x := [2]byte{'a', 'b'}
		b := x[:]
		x, str := [2]byte{'c', 'd'}, string(b)
		fmt.Println("04", string(x[:]), str)
	}
	{
		x := node{val: 1}
		p := &x
		x, same := node{val: 9}, *p == node{val: 1}
		fmt.Println("05", x.val, same)
	}
	{
		x := node{val: 1}
		w := wrap{&x}
		x, v := node{val: 9}, w.val
		fmt.Println("06", x.val, v)
	}
	{
		x := node{val: 1}
		inc := x.inc
		x, r := node{val: 9}, inc()
		fmt.Println("07", x.val, r)
	}
	{
		x := node{val: 1}
		var s fmt.Stringer = &x
		x, str := node{val: 9}, s.String()
		fmt.Println("08", x.val, str)
	}
	{
		x := 1
		m := map[string]*int{"k": &x}
		x, v := 9, *m["k"]
		fmt.Println("09", x, v)
	}
	{
		arr := [2]int{1, 2}
		pa := &arr
		arr, v := [2]int{8, 9}, pa[0]
		fmt.Println("10", arr, v)
	}
	{
		x := 1
		p := &x
		x, m := 9, max(*p, 0)
		fmt.Println("11", x, m)
	}
	{
		x := [3]int{1, 2, 3}
		view := x[:]
		x, n := [3]int{9, 9, 9}, copy(view, []int{5, 6})
		fmt.Println("12", x, n, view)
	}
	{
		x := [3]int{1, 2, 3}
		view := x[:]
		x, s := [3]int{9, 9, 9}, append(view[:1], 5)
		fmt.Println("13", x, s)
	}
	{
		x := 1
		q := holder{p: &x}
		x, v := 9, *q.p
		fmt.Println("14", x, v)
	}
	{
		x := 1
		p := &x
		x, fresh := 9, new(*p)
		fmt.Println("15", x, *fresh)
	}
	{
		i := 0
		p := &i
		n := 0
		for ; i < 3; i, _ = i+1, *p {
			n += *p
		}
		fmt.Println("16", i, n)
	}
	{
		x := 1
		p := &x
		if x, _ = 9, *p; x > 0 {
			fmt.Println("17", x, *p)
		}
		switch x, _ = 4, *p; x {
		case 4:
			fmt.Println("18", x)
		}
	}
	{
		x, y := 1, 2
		p, q := &x, &y
		x, y, z := 5, *p, *q
		a, x, b := *p, 6, *p
		fmt.Println("19", x, y, z, a, b)
	}
	{
		x := node{val: 1, arr: [2]int{3, 4}}
		p := &x.arr[1]
		x, v := node{val: 9}, *p
		fmt.Println("20", x, v)
	}
	fmt.Println("21", arrayOf([3]byte{'a', 'b', 'c'}, [3]byte{'x', 'y', 'z'}), elemOf([3]byte{'a', 'b', 'c'}, [3]byte{'x', 'y', 'z'}))
	{
		x := [2]byte{'a', 'b'}
		fmt.Println("22", text(x[:], &x), text("st", &x))
	}
	{
		x := 1
		p := &x
		func() {
			x, _ = 9, *p
			x, _ = x+1, *p
		}()
		fmt.Println("23", x)
	}
}
