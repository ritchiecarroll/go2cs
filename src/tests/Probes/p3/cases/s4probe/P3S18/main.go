package main

import "fmt"

// NOTE 1: a slice expression of an erased P reached by another route (CS0021 at 505ea078f4)
func otherSlice[P *[3]int](ps []P, pp *P) int {
	s := ps[0][:]
	s[0] = 41
	t := (*pp)[1:]
	t[0] = 42
	return len(s) + len(t)
}

// controls, right at 505ea078f4: the own name, and the unerased form by another route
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

// NOTE 2: the own name of an erased P converted to its plain pointer type (CS0030 at 505ea078f4)
func convPlain[P *[3]int](p P) int {
	(*[3]int)(p)[1] = 41
	return (*[3]int)(p)[1]
}

// control, right at 505ea078f4
func convSame[P *[3]int](p P) int {
	P(p)[2] = 46
	return P(p)[2]
}

func main() {
	x := [3]int{1, 2, 3}
	y := [3]int{4, 5, 6}
	px := &x
	fmt.Println("slice", otherSlice([]*[3]int{&x}, &px), x)
	fmt.Println("sliceOwn", sliceOwn(&x), x)
	fmt.Println("sliceTilde", sliceTilde(&x, []*[3]int{&y}), x, y)
	fmt.Println("convPlain", convPlain(&x), x)
	fmt.Println("convSame", convSame(&x), x)
}
