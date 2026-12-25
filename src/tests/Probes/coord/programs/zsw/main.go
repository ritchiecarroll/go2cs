package main

import "fmt"

type S[E any] struct {
	e E
	n int
	a [2]int
}

type T[E ~[2]int] struct {
	v E
	n int
}

func whole[E any](x, y S[E]) S[E] {
	x, x.n = y, 5
	return x
}

func wholeE[E any](x, y S[E], e E) S[E] {
	x, x.e = y, e
	return x
}

func wholeT[E ~[2]int](x, y T[E]) T[E] {
	x, x.n = y, 5
	return x
}

func wholeTv[E ~[2]int](x, y T[E]) T[E] {
	x, x.v[0] = y, 5
	return x
}

func arr[P ~[2]int](x, y P) P {
	x, x[0] = y, 5
	return x
}

func arr2[E any](x, y [2]E, e E) [2]E {
	x, x[0] = y, e
	return x
}

func part[E any](x, y S[E]) (S[E], int) {
	n := 0
	x.n, n = 7, x.n
	return x, n
}

func rev[E any](x, y S[E]) (S[E], S[E]) {
	x.n, y = 9, x
	return x, y
}

func rot[P ~[2]int](a, b, c P) (P, P, P) {
	a, b, c = b, c, a
	return a, b, c
}

func rotS[E any](a, b, c S[E]) (S[E], S[E], S[E]) {
	a, b, c = b, c, a
	return a, b, c
}

func ptr[P ~[2]int](p *P, x P) (P, P) {
	*p, x = x, *p
	return *p, x
}

func ptrS[E any](p *S[E], x S[E]) (S[E], S[E]) {
	*p, x = x, *p
	return *p, x
}

func two[P ~[2]int](a, b P) (P, P) { return b, a }

func call[P ~[2]int](a, b P) (P, P) {
	a, b = two(a, b)
	return a, b
}

func callS[E any](a, b S[E]) (S[E], S[E]) {
	f := func(a, b S[E]) (S[E], S[E]) { return b, a }
	a, b = f(a, b)
	return a, b
}

func named[P ~[2]int](a P) (res P) {
	defer func() { res[0] = 77 }()
	res = a
	v := res
	v[1] = 9
	return
}

func namedS[E any](a S[E]) (res S[E]) {
	defer func() { res.n = 77 }()
	res = a
	v := res
	v.a[1] = 9
	return
}

func mapSide[P ~[2]int](m map[string]P, x P) (P, P) {
	m["a"], x = x, m["a"]
	return m["a"], x
}

func recvSide[P ~[2]int](c chan P, x P) (P, P) {
	var y P
	y, x = x, <-c
	x[0]++
	return y, x
}

func slc[P ~[2]int](s []P, x P) ([]P, P) {
	s[0], x = x, s[0]
	x[1] = 55
	return s, x
}

func outer[P ~[2]int](x, y P) (P, P) {
	for i := 0; i < 3; i++ {
		x, y = y, x
		x[0] += i
	}
	return x, y
}

type arrT [2]int

func main() {
	s1 := S[[2]int]{e: [2]int{1, 2}, n: 1, a: [2]int{3, 4}}
	s2 := S[[2]int]{e: [2]int{5, 6}, n: 2, a: [2]int{7, 8}}
	s3 := S[[2]int]{e: [2]int{9, 10}, n: 3, a: [2]int{11, 12}}
	fmt.Println(whole(s1, s2), wholeE(s1, s2, [2]int{0, 9}))
	i1, i2 := S[int]{e: 1, n: 1}, S[int]{e: 2, n: 2}
	fmt.Println(whole(i1, i2), wholeE(i1, i2, 8))
	t1, t2 := T[arrT]{arrT{1, 2}, 1}, T[arrT]{arrT{3, 4}, 2}
	fmt.Println(wholeT(t1, t2), wholeTv(t1, t2))
	fmt.Println(arr(arrT{1, 2}, arrT{3, 4}), arr2([2][2]int{{1, 2}, {3, 4}}, [2][2]int{{5, 6}, {7, 8}}, [2]int{0, 1}))
	fmt.Println(arr2([2]int{1, 2}, [2]int{3, 4}, 9))
	fmt.Println(part(s1, s2))
	fmt.Println(rev(s1, s2))
	fmt.Println(rot(arrT{1, 2}, arrT{3, 4}, arrT{5, 6}))
	fmt.Println(rotS(s1, s2, s3))
	p := arrT{1, 2}
	fmt.Println(ptr(&p, arrT{3, 4}))
	q := s1
	fmt.Println(ptrS(&q, s2))
	fmt.Println(call(arrT{1, 2}, arrT{3, 4}))
	fmt.Println(callS(s1, s2))
	fmt.Println(named(arrT{1, 2}))
	fmt.Println(namedS(s1))
	fmt.Println(mapSide(map[string]arrT{"a": {1, 2}}, arrT{3, 4}))
	c := make(chan arrT, 1)
	c <- arrT{5, 6}
	fmt.Println(recvSide(c, arrT{3, 4}))
	fmt.Println(slc([]arrT{{1, 2}, {3, 4}}, arrT{5, 6}))
	fmt.Println(outer(arrT{1, 2}, arrT{3, 4}))
	fmt.Println(s1, s2, s3)
}
