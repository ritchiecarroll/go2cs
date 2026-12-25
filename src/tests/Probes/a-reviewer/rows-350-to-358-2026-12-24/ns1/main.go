// p := new(T) with *p = x on the next line, in generic functions, for type arguments that hold arrays and for ones
// that do not. Each form stores from a different kind of x, then changes x or *p through a callback and shows both.
package main

import "fmt"

type Box[T any] struct{ V T }

type Arr [3]int

type St struct {
	A [2]int
	N string
}

type Deep struct {
	In [2][2]int
	S  St
}

func fromField[T any](b *Box[T], mut func(*T)) (T, T) {
	p := new(T)
	*p = b.V
	mut(&b.V)
	return *p, b.V
}

func fromFieldMutP[T any](b *Box[T], mut func(*T)) (T, T) {
	p := new(T)
	*p = b.V
	mut(p)
	return *p, b.V
}

func fromParam[T any](x T, mut func(*T)) (T, T) {
	p := new(T)
	*p = x
	mut(&x)
	return *p, x
}

func fromParamMutP[T any](x T, mut func(*T)) (T, T) {
	p := new(T)
	*p = x
	mut(p)
	return *p, x
}

func fromSlice[T any](s []T, mut func(*T)) (T, T) {
	p := new(T)
	*p = s[0]
	mut(&s[0])
	return *p, s[0]
}

func fromSliceMutP[T any](s []T, mut func(*T)) (T, T) {
	p := new(T)
	*p = s[0]
	mut(p)
	return *p, s[0]
}

func fromMap[T any](m map[string]T, mut func(*T)) (T, T) {
	p := new(T)
	*p = m["k"]
	mut(p)
	return *p, m["k"]
}

func fromDeref[T any](q *T, mut func(*T)) (T, T) {
	p := new(T)
	*p = *q
	mut(q)
	return *p, *q
}

func fromDerefMutP[T any](q *T, mut func(*T)) (T, T) {
	p := new(T)
	*p = *q
	mut(p)
	return *p, *q
}

func fromArray[T any](a [2]T, mut func(*T)) (T, T) {
	p := new(T)
	*p = a[1]
	mut(&a[1])
	return *p, a[1]
}

func fromArrayMutP[T any](a [2]T, mut func(*T)) (T, T) {
	p := new(T)
	*p = a[1]
	mut(p)
	return *p, a[1]
}

func fromChan[T any](c chan T, x T, mut func(*T)) (T, T) {
	c <- x
	p := new(T)
	*p = <-c
	mut(&x)
	return *p, x
}

func fromCall[T any](get func() T, mut func(*T)) (T, T) {
	p := new(T)
	*p = get()
	mut(p)
	return *p, get()
}

func fromAssert[T any](v any, mut func(*T)) (T, T) {
	p := new(T)
	*p = v.(T)
	mut(p)
	return *p, v.(T)
}

func fromClosure[T any](x T, mut func(*T)) (T, T) {
	f := func() (T, T) {
		p := new(T)
		*p = x
		mut(&x)
		return *p, x
	}
	return f()
}

func fromNested[T any](b *Box[Box[T]], mut func(*T)) (T, T) {
	p := new(Box[T])
	*p = b.V
	mut(&b.V.V)
	return p.V, b.V.V
}

func fromNestedMutP[T any](b *Box[Box[T]], mut func(*T)) (T, T) {
	p := new(Box[T])
	*p = b.V
	mut(&p.V)
	return p.V, b.V.V
}

func fromPair[T any](x [2]T, mut func(*T)) ([2]T, [2]T) {
	p := new([2]T)
	*p = x
	mut(&x[0])
	return *p, x
}

func fromPairMutP[T any](x [2]T, mut func(*T)) ([2]T, [2]T) {
	p := new([2]T)
	*p = x
	mut(&p[1])
	return *p, x
}

func inSwitch[T any](k int, x T, mut func(*T)) (T, T) {
	switch k {
	case 1:
		p := new(T)
		*p = x
		mut(&x)
		return *p, x
	default:
		p := new(T)
		*p = x
		mut(p)
		return *p, x
	}
}

func twice[T any](x T, y T, mut func(*T)) (T, T, T) {
	p := new(T)
	*p = x
	q := new(T)
	*q = *p
	mut(p)
	*p = y
	mut(&y)
	return *p, *q, y
}

func all[T any](tag string, x T, mut func(*T)) {
	a, b := fromField(&Box[T]{x}, mut)
	fmt.Println(tag, "01", a, b)
	a, b = fromFieldMutP(&Box[T]{x}, mut)
	fmt.Println(tag, "02", a, b)
	a, b = fromParam(x, mut)
	fmt.Println(tag, "03", a, b)
	a, b = fromParamMutP(x, mut)
	fmt.Println(tag, "04", a, b)
	a, b = fromSlice([]T{x, x}, mut)
	fmt.Println(tag, "05", a, b)
	a, b = fromSliceMutP([]T{x, x}, mut)
	fmt.Println(tag, "06", a, b)
	a, b = fromMap(map[string]T{"k": x}, mut)
	fmt.Println(tag, "07", a, b)
	y := x
	a, b = fromDeref(&y, mut)
	fmt.Println(tag, "08", a, b, y)
	y = x
	a, b = fromDerefMutP(&y, mut)
	fmt.Println(tag, "09", a, b, y)
	a, b = fromArray([2]T{x, x}, mut)
	fmt.Println(tag, "10", a, b)
	a, b = fromArrayMutP([2]T{x, x}, mut)
	fmt.Println(tag, "11", a, b)
	a, b = fromChan(make(chan T, 1), x, mut)
	fmt.Println(tag, "12", a, b)
	z := x
	a, b = fromCall(func() T { return z }, mut)
	fmt.Println(tag, "13", a, b, z)
	a, b = fromAssert(any(x), mut)
	fmt.Println(tag, "14", a, b)
	a, b = fromClosure(x, mut)
	fmt.Println(tag, "15", a, b)
	a, b = fromNested(&Box[Box[T]]{Box[T]{x}}, mut)
	fmt.Println(tag, "16", a, b)
	a, b = fromNestedMutP(&Box[Box[T]]{Box[T]{x}}, mut)
	fmt.Println(tag, "17", a, b)
	c, d := fromPair([2]T{x, x}, mut)
	fmt.Println(tag, "18", c, d)
	c, d = fromPairMutP([2]T{x, x}, mut)
	fmt.Println(tag, "19", c, d)
	a, b = inSwitch(1, x, mut)
	fmt.Println(tag, "20", a, b)
	a, b = inSwitch(2, x, mut)
	fmt.Println(tag, "21", a, b)
	e, f, g := twice(x, x, mut)
	fmt.Println(tag, "22", e, f, g, x)
}

func main() {
	all("int", 7, func(p *int) { *p += 100 })
	all("str", "s", func(p *string) { *p += "!" })
	all("arr", [3]int{1, 2, 3}, func(p *[3]int) { p[1] += 100 })
	all("Arr", Arr{1, 2, 3}, func(p *Arr) { p[2] += 100 })
	all("a2d", [2][2]string{{"a", "b"}, {"c", "d"}}, func(p *[2][2]string) { p[1][0] += "!" })
	all("St", St{[2]int{1, 2}, "n"}, func(p *St) { p.A[0] += 100; p.N += "!" })
	all("Deep", Deep{[2][2]int{{1, 2}, {3, 4}}, St{[2]int{5, 6}, "n"}}, func(p *Deep) { p.In[1][1] += 100; p.S.A[1] += 100 })
	all("anon", struct{ A [2]int }{[2]int{1, 2}}, func(p *struct{ A [2]int }) { p.A[1] += 100 })
	all("box", Box[[2]int]{[2]int{1, 2}}, func(p *Box[[2]int]) { p.V[0] += 100 })
	all("arrSt", [2]St{{[2]int{1, 2}, "a"}, {[2]int{3, 4}, "b"}}, func(p *[2]St) { p[1].A[1] += 100 })
	all("slice", []int{1, 2}, func(p *[]int) { (*p)[0] += 100 })
	all("arrSl", [2][]int{{1}, {2}}, func(p *[2][]int) { p[0] = []int{9}; p[1][0] += 100 })
}
