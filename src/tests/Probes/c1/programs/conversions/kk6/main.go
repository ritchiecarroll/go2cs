package main

import (
	"fmt"
	"time"
	"unsafe"
)

type B bool

func (b B) Not() B { return !b }

type Str string

func (s Str) Len() int { return len(s) }

type C complex128

func (c C) Re() float64 { return real(c) }

type L []int

func (l L) Sum() (n int) {
	for _, v := range l {
		n += v
	}
	return
}

type M map[string]int
type A [3]int

func (a A) Last() int { return a[2] }

type T struct{ a, b int }

func (t T) Sum() int { return t.a + t.b }
func (t *T) Inc() *T { t.a++; return t }

type F func(int) int

func (f F) Twice(n int) int { return f(f(n)) }

type D = time.Duration
type I = int
type Al = Str
type NN N
type N int64
type P uintptr
type R rune
type Ch chan int

type Er interface{ Sum() int }

func main() {
	a, b, c := B(true), B(false), B(true)
	fmt.Println("bool:", !B(a && b), B(a || b).Not(), B(a && b) || c, B(a || b) && b, B(a == c) != c, bool(B(a && b)) || true, !B(!a), !bool(a && b), bool(a || b) && bool(b))
	x, y := 3, 4
	fmt.Println("bool of a comparison:", !B(x < y), B(x < y) && b, B(x < y || x > 9).Not(), B(x == y) == b, !bool(x < y), bool(x < y) == bool(y < x))
	s, t := Str("ab"), Str("cd")
	fmt.Println("string:", Str(s + t)[0], len(Str(s+t)), Str(s+t).Len(), Str(s + t)[1:], Str(s+t) < t, "x"+Str(s+t)+"y", string(Str(s+t))+"z", string(s + t)[1], len(string("q"+string(s))), []byte(Str(s + t))[2], Al(s + t)[3])
	for i, r := range Str(s + t) {
		fmt.Print(i, string(r), " ")
	}
	fmt.Println()
	u, v := C(1+2i), C(3-1i)
	fmt.Println("complex:", C(u+v)*2, -C(u-v), C(u+v).Re(), complex128(C(u-v)), C(u*v)/C(u+v), real(C(u+v)))
	d, e := D(7), D(2)
	fmt.Println("alias:", D(d+e)*2, -D(d-e), D(d-e).String(), I(x+y)*2, -I(x-y), float64(I(x/y))+1, float64(x/y), int64(D(d/e))*10, time.Duration(d-e)*3)
	n, o := NN(9), NN(2)
	fmt.Println("over a named type:", NN(n+o)*2, -NN(n-o), NN(N(n)+N(o))*2, N(NN(n-o))*2, N(n-o)*2, float64(NN(n/o)))
	p, q := P(9), P(2)
	r, w := R('a'), R(2)
	fmt.Println("uintptr, rune:", P(p+q)*2, uintptr(P(p-q))*2, P(p-q)<<1, R(r+w)-1, string(rune(R(r+w))), string(R(r+w)))
	l := L{1, 2, 3}
	fmt.Println("slice:", L(l)[1], L(l[1:])[0], L(append(l, 4)).Sum(), len(L(append(l, 4))), []int(l)[2], L(l[:2]).Sum(), L([]int{5, 6}).Sum())
	m := M{"a": 1}
	fmt.Println("map, array:", M(m)["a"], len(M(m)), A(A{1, 2, 3})[1], A([3]int{4, 5, 6}).Last(), A(l).Last(), (*A)(l)[0])
	z := &T{1, 2}
	fmt.Println("struct, pointer:", T(*z).Sum(), (*T)(z).a, (*T)(z).Inc().b, (*T)(&T{5, 6}).Sum(), T(T{7, 8}).Sum(), *(*T)(z), (*T)(unsafe.Pointer(z)).a)
	f := F(func(n int) int { return n * 3 })
	fmt.Println("func:", F(f).Twice(2), F(f)(5), F(func(n int) int { return n - 1 }).Twice(9), (func(int) int)(f)(4))
	ch := Ch(make(chan int, 2))
	Ch(ch) <- 4
	fmt.Println("chan, interface:", <-Ch(ch), Er(*z).Sum(), Er(Er(z)).Sum(), error(error(nil)) == nil, any(any(3)).(int)*2)
	i8, j8 := int8(100), int8(50)
	fmt.Println("small unnamed:", int8(i8+j8)/2, -int8(i8+j8), int(int8(i8+j8))*2, uint8(i8-j8)>>1, uint32(uint32(x)-uint32(y))/2)
}
