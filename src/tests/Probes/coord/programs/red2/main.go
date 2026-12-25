package main

import (
	"fmt"
	"strings"
)

type N int
type S struct {
	a int
	p *S
	l []int
	m map[string]int
}
type Str string

func (s S) V() int       { return s.a }
func (s *S) P() int      { s.a++; return s.a }
func id(x int) int       { return x }
func two() (int, error)  { return 2, nil }

func main() {
	x, y := 7, 3
	n, o := N(7), N(3)
	fmt.Println(x - -y, x+ +y, - -x, ^ ^x, -(-x), x-(-y), -x- -y, x*-y, x/ -y, x & ^y, x&^y, x ^ ^y, x ^ -y, ^x&y, -x%y, -(x % y), -x<<1, ^x>>1, +x)
	fmt.Println(n- -o, - -n, ^ ^n, n*-o, n & ^o, n&^o, -n%o, ^n>>1, -n<<1)
	b := x > y
	fmt.Println(!!b, !(!b), !b == false, !b != true, !(x > y), !(x > y) == b)
	s := S{a: 1, l: []int{1, 2, 3, 4}, m: map[string]int{"k": 1}}
	s.p = &s
	fmt.Println(*&x, *&s.a, (*&s).a, (&s).a, (*(&s)).a, *(&(s.a)), (*s.p).a, (*(*s.p).p).a, (&(*s.p)).a, (&s).V(), (*&s).V(), (&s).P(), (*s.p).P(), s.a)
	p := &x
	pp := &p
	**pp = 9
	*&*p += 1
	(*(*pp))++
	fmt.Println(x, *p, **pp, *&**pp, *p**p, *p/ *p, x / *p, -*p, -*p-*p, ^*p)
	fmt.Println(s.l[:][1:][0], len(s.l[:][:2][1:]), cap(s.l[0:2:3]), (s.l)[(1)], ((s).l[1:3])[1], s.l[len(s.l)-1], s.l[id(1)+1], (((s.l))))
	l := []int([]int(s.l))
	l[0] = 50
	fmt.Println(s.l[0], string(string("ab")+"c"), string([]byte([]byte("xy"))), Str(Str("q")+"r"), int(int(int(x))), []byte(string([]byte("z"))))
	if (x > y) && ((y < x) || (false)) {
		fmt.Println("yes")
	}
	if v := (x); (v) > (y) {
		fmt.Println((v))
	}
	for i := (0); (i) < (2); (i)++ {
		fmt.Print((i), ";")
	}
	switch (x) {
	case (11), (12):
		fmt.Println(" eleven")
	default:
		fmt.Println(" no")
	}
	(x) = (5)
	(s.a), (y) = (y), (s.a)
	(*p) *= (2)
	fmt.Println((x), s.a, y, (fmt.Sprint)("f"), (strings.ToUpper)("up"), (func(a int) int { return a * 2 })(4))
	v, _ := (two())
	(s.m)["k"] += (4)
	(s.m)[("k")]++
	delete((s.m), ("z"))
	fmt.Println(v, s.m, len((s.m)), (<-func() chan int { c := make(chan int, 1); c <- 5; return c }()))
	var e interface{} = (n)
	t, ok := (e).(N)
	fmt.Println((t), (ok), (e).(N) == (7), (e) != nil, (interface{})(x) == (interface{})(10))
	type G = func(int) int
	f := (G)(id)
	fmt.Println((f)(3), ((G)(id))(4), (*(&f))(5), (S.V)(s), ((*S).P)(&s), (S).V(s), (*S).P(&s))
	c := 'a' + 1
	c += (rune)(1)
	fmt.Println(c, string(rune(c)), (rune)('z'), -'a', 'z'-'a'+1, 1-(2-3), 1-2-3, 8/(4/2), 8/4/2, 8%(5%3), 2*(3+4), 2*3+4, 1<<(1+2), 1<<1+2, (1|2)&2, 1|2&2, 5&(3|4), 5&3|4)
}
