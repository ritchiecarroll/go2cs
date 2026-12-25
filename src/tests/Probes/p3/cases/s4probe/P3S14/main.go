package main

import "fmt"

func viaTaken[P *[3]int](p P, o P) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func otherSlice[P *[3]int](ps []P, pp *P) int {
	s := ps[0][:]
	s[0] = 41
	t := (*pp)[1:]
	t[0] = 42
	return len(s) + len(t)
}

func takenPlain(p *[3]int, o *[3]int) int {
	pp := &p
	p[1] = 190
	p[1] += 2
	(*pp)[2]--
	*pp = o
	p[0] = 33
	return p[0] + (*pp)[0]
}

func sliceOwn[P *[3]int](p P) int {
	s := p[:]
	s[0] = 43
	return len(s) + len(p[1:])
}

func sliceTilde[P ~*[3]int](p P, ps []P) int {
	s := p[:]
	s[0] = 44
	t := ps[0][1:]
	t[0] = 45
	return len(s) + len(t)
}

func convPlain[P *[3]int](p P) int {
	(*[3]int)(p)[1] = 41
	return (*[3]int)(p)[1]
}

func main() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	px := &x
	fmt.Println("taken", viaTaken(&x, &y), x, y)
	fmt.Println("takenPlain", takenPlain(&x, &y), x, y)
	fmt.Println("slice", otherSlice([]*[3]int{&x}, &px), x)
	fmt.Println("sliceOwn", sliceOwn(&x), x)
	fmt.Println("convPlain", convPlain(&x), x)
	fmt.Println("sliceTilde", sliceTilde(&x, []*[3]int{&y}), x, y)
}
