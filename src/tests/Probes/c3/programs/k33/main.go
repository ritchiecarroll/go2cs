package main

import "fmt"

type pair struct{ a, b int }

func main() {
	x := 1
	bump := func() int { x++; return 9 }
	switch 2 {
	case bump():
		fmt.Println("nine")
	case func() int { return x }():
		fmt.Println("two")
	default:
		fmt.Println("none", x)
	}

	arr := [2]int{1, 1}
	set := func() int { arr[0]++; return 9 }
	switch 2 {
	case set():
		fmt.Println("nine")
	case func() int { return arr[0] }():
		fmt.Println("two arr")
	default:
		fmt.Println("none", arr)
	}

	y := 1
	switch y = 5; 5 {
	case func() int { return y }():
		fmt.Println("init")
	default:
		fmt.Println("none", y)
	}

	// Slices, maps, pointers and structs reassigned by an earlier label.
	s, m, p, q := []int{1}, map[string]int{"k": 1}, &pair{1, 1}, pair{1, 1}
	renew := func() bool { s, m, p, q = []int{2}, map[string]int{"k": 2}, &pair{2, 2}, pair{2, 2}; return false }
	switch {
	case renew():
	case func() bool { return s[0] == 2 && m["k"] == 2 && p.a == 2 && q.a == 2 }():
		fmt.Println("renewed")
	default:
		fmt.Println("stale", s, m, *p, q)
	}

	// Reassigned by a literal in a label itself, and by the init statement.
	t := []int{1}
	switch t = []int{3}; {
	case func() bool { t = []int{4}; return false }(), func() bool { return t[0] == 5 }():
		fmt.Println("no")
	case func() bool { return t[0] == 4 }():
		fmt.Println("four")
	default:
		fmt.Println("stale", t)
	}

	// Reassigned by a plain call in the tag and by a method.
	u := []int{1}
	fresh := func() int { u = []int{7}; return 7 }
	switch fresh() {
	case func() int { return u[0] }():
		fmt.Println("seven")
	default:
		fmt.Println("stale", u)
	}

	// Reassigned in the body reached by fallthrough.
	w := []int{1}
	switch {
	case len(w) == 1:
		w = []int{8, 8}
		fallthrough
	case func() bool { return len(w) == 2 }():
		fmt.Println(len(w), func() int { return w[0] }())
	}
}
