package main

import "fmt"

func pair() (int, int) { return 31, 32 }

func set(q *int, v int) { *q = v }

// an erased P reached by another route, in the other places an index can stand
func places[P *[3]int](ps []P, pp *P, m map[string]int) int {
	ps[0][0], ps[0][1] = ps[0][1], ps[0][0]
	(*pp)[1], (*pp)[2] = pair()
	v, ok := m["k"]
	ps[0][2], ok = m["k"]
	_ = v
	for ps[0][0] = 0; ps[0][0] < 3; ps[0][0]++ {
	}
	tab := []int{10, 20, 30, 40}
	n := tab[ps[0][0]]
	lit := []int{ps[0][1], (*pp)[2]}
	switch ps[0][1] {
	case 31:
		n += 1000
	}
	if (*pp)[2] == 7 && ok {
		n += 2000
	}
	ps[0][1] <<= 1
	(*pp)[2] |= 8
	defer set(&ps[0][0], 99)
	f := func() int { return ps[0][1] + (*pp)[2] }
	return n + lit[0] + lit[1] + f()
}

func placesT[P ~*[3]int](ps []P, pp *P, m map[string]int) int {
	ps[0][0], ps[0][1] = ps[0][1], ps[0][0]
	(*pp)[1], (*pp)[2] = pair()
	_, ok := m["k"]
	ps[0][2], ok = m["k"]
	for ps[0][0] = 0; ps[0][0] < 3; ps[0][0]++ {
	}
	tab := []int{10, 20, 30, 40}
	n := tab[ps[0][0]]
	lit := []int{ps[0][1], (*pp)[2]}
	if (*pp)[2] == 7 && ok {
		n += 2000
	}
	ps[0][1] <<= 1
	(*pp)[2] |= 8
	defer set(&ps[0][0], 98)
	f := func() int { return ps[0][1] + (*pp)[2] }
	return n + lit[0] + lit[1] + f()
}

func main() {
	x := [3]int{1, 2, 3}
	px := &x
	fmt.Println("places", places([]*[3]int{&x}, &px, map[string]int{"k": 7}), x)
	fmt.Println("placesT", placesT([]*[3]int{&x}, &px, map[string]int{"k": 7}), x)
}
