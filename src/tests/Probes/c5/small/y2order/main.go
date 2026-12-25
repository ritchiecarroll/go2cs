package main

import "fmt"

var g, x int
var b = []byte("ab")
var s = []int{1, 2}
var arr = [2]int{1, 2}

func f() int                   { g = 7; return 1 }
func h() int                   { x = 9; return 2 }
func pair(a, b int) (int, int) { return a, b }
func setb() string             { b[0] = 'z'; return "!" }
func sets() int                { s[0] = 50; return 3 }
func use(a [2]int, n int)      { fmt.Println("conv", a, n) }
func lab() [2]int              { arr = [2]int{5, 5}; return [2]int{0, 0} }

func main() {
	fmt.Println("map", map[int]int{g: f()})
	v, w := pair(x, h())
	fmt.Println("multi", v, w)
	m := map[int]string{2: "two", 3: "three", 11: "eleven", 12: "twelve"}
	x = 1
	y, ok := m[x+h()]
	fmt.Println("commaok", y, ok)
	fmt.Println("bytes", string(b)+setb())
	use([2]int(s), sets())
	switch arr {
	case lab():
		fmt.Println("first")
	case [2]int{1, 2}:
		fmt.Println("kept")
	default:
		fmt.Println("changed")
	}
}
