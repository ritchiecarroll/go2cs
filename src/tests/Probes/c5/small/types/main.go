package main

import "fmt"

type P struct{ a, b int }

func try(f func()) {
	defer func() { r := recover(); fmt.Print(r != nil, " ") }()
	f()
}

// other target of a blank assignment, read by a later call
func main() {
	xs := []int{1, 2}
	get := func() int { return xs[0] }
	seen := 0
	see := func() int { seen = get(); return seen }
	xs[0], _ = 5, see()
	fmt.Println("element and blank", xs, seen)
	p := &P{1, 2}
	seeP := func() int { seen = p.a; return seen }
	p.a, _ = 9, seeP()
	fmt.Println("field and blank", *p, seen)

	s := []int{1, 2, 3}
	var np *P
	var nm map[string]int
	try(func() { s[0], np.a, s[1] = 10, 20, 30 })
	fmt.Println(s)
	try(func() { s[1], nm["x"] = 11, 12 })
	fmt.Println(s)
	mk := map[any]int{}
	var bad any = []int{1}
	try(func() { mk["ok"], mk[bad] = 1, 2 })
	fmt.Println(len(mk))
	try(func() { p.a, s[7] = 100, 1 })
	fmt.Println(*p)
	var arr [4]int
	n := 4
	try(func() { arr[1], arr[2], arr[n], arr[3] = 1, 2, 3, 4 })
	fmt.Println(arr)
	str := "a"
	try(func() { str, s[8] = str+"b", 1 })
	fmt.Println(str)
	try(func() { s[0], s[9] = s[1], 1 })
	fmt.Println("known issue form", s)
}
