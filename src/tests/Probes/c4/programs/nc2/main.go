package main

import "fmt"

const (
	named  = 6
	letter = 'b'
	half   = 0.5
	big    = 1 << 40
	typed  int64 = 5
)

func sh(n int, v any) { fmt.Printf("%d %T %v\n", n, v, v) }

func two() (int, any) { return 3, named + 'a' }

func main() {
	a := named + 'a'
	sh(1, a)
	b := 'a' + named
	sh(2, b)
	c := letter + 1
	sh(3, c)
	d := letter - 'a'
	sh(4, d)
	e := (3 &^ 1) + 'a'
	sh(5, e)
	f := 'a' &^ 32
	sh(6, f)
	g := 'a' | 1
	sh(7, g)
	h := letter &^ 32
	sh(8, h)
	i := named * half
	sh(9, i)
	j := named + half
	sh(10, j)
	k := -(named | 1)
	sh(11, k)
	l := big | 1
	sh(12, l)
	m := typed | named
	sh(13, m)
	n := -letter
	sh(14, n)
	o := ^letter
	sh(15, o)
	p := letter << 2
	sh(16, p)
	q := (named &^ 1) * 1.5
	sh(17, q)
	r := -(3 &^ 1) * 2i
	sh(18, r)
	sh(19, named+'a')
	sh(20, 'a'|1)
	sh(21, letter|1)
	sh(22, -(3&^1)+'a')
	sh(23, -(3 &^ 1))
	sh(24, named|1)
	sh(25, big|1)
	sh(26, (3|1)*half)
	sh(27, []any{'a' + named, -(3 | 1), letter}[0])
	_, x := two()
	sh(28, x)
	switch y := any(named + 'a').(type) {
	case rune:
		fmt.Println("rune", y)
	default:
		fmt.Printf("%T\n", y)
	}
	z := []rune{'a' + named, -(3 | 1) + 'z'}
	fmt.Println(z,)
	s, t := -(3|1)+'c', 'c'-(3|1)
	sh(29, s)
	sh(30, t)
	var u = -(3 | 1) + 'c'
	sh(31, u)
	for v, w := -(3|1)+'c', 0; w < 1; w++ {
		sh(32, v)
	}
	if v := (3|1)*'\x02' + 'c'; v > 0 {
		sh(33, v)
	}
}
