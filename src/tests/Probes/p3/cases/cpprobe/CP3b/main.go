package main

import "fmt"

type IntPtr *int
type SlicePtr *[]int
type ArrPtr *[3]int
type FuncPtr *func() int
type MapPtr *map[string]int
type PP **int

func gderef[E any, P ~*E](p P) E { return *p }

func gconv[E any, P ~*E](q *E) P { return P(q) }

func gback[E any, P ~*E](p P) *E { return (*E)(p) }

func gset[E any, P ~*E](p P, e E) { *p = e }

func viaInt[P ~*int](p P) int {
	*p += 2
	(*p)++
	return *p + 1
}

func pslice[P ~*[]int](p P) int {
	*p = append(*p, 5)
	return len(*p) + (*p)[0]
}

func parr[P ~*[3]int](p P) int {
	(*p)[1] = 4
	s := 0
	for _, x := range *p {
		s += x
	}
	return s + len(*p)
}

func pfunc[P ~*func() int](p P) int { return (*p)() }

func pmap[P ~*map[string]int](p P) int {
	(*p)["k"]++
	return (*p)["k"]
}

func ppi[P ~**int](p P) int { return **p }

func main() {
	i := 3
	fmt.Println(gderef(IntPtr(&i)), gderef(&i), *gconv[int, IntPtr](&i), *gback(IntPtr(&i)))
	gset(IntPtr(&i), 10)
	v1 := viaInt(IntPtr(&i))
	v2 := viaInt(&i)
	fmt.Println(v1, v2, i)
	s := []int{1, 2}
	s1 := pslice(SlicePtr(&s))
	s2 := pslice(&s)
	fmt.Println(s1, s2, len(s))
	a := [3]int{1, 2, 3}
	a1 := parr(ArrPtr(&a))
	a2 := parr(&a)
	fmt.Println(a1, a2, a)
	f := func() int { return 42 }
	fmt.Println(pfunc(FuncPtr(&f)), pfunc(&f))
	m := map[string]int{}
	m1 := pmap(MapPtr(&m))
	m2 := pmap(&m)
	fmt.Println(m1, m2, m["k"])
	pi := &i
	fmt.Println(ppi(PP(&pi)), ppi(&pi))
}
