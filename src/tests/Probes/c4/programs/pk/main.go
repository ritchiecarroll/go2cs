package main

import "fmt"

func h(n int) int        { fmt.Print("h", n, " "); return n }
func g(n int) (int, int) { fmt.Print("g", n, " "); return n, n + 1 }
func f(a, b int) int     { fmt.Print("f", a, " "); return a + b }
func k(a, b int) int     { fmt.Print("k", a, " "); return a + b }
func ok(n int) bool      { fmt.Print("o", n, " "); return n%2 == 1 }

var a = k(h(1), f(g(2))) + f(g(3))
var b, c = k(h(4), f(g(5))), f(g(6))
var d = h(7) == f(g(8)) && ok(9)
var e = []bool{h(3) == f(g(1)) && ok(9), f(g(10)) > 0}
var m = map[int]int{k(h(11), f(g(12))): f(g(13))}

func main() {
	fmt.Println(a, b, c, d, e, m)
	x := ok(1) && k(h(1), f(g(2)))+f(g(3)) > 0
	switch k(h(1), f(g(2))) + f(g(3)) {
	case k(h(4), f(g(5))) + f(g(6)):
	}
	if ok(3) || k(h(1), f(g(2)))+f(g(3)) > 0 {
		fmt.Println(x)
	}
	for i := k(h(1), f(g(2))) + f(g(3)); i < 0 || k(h(4), f(g(5)))+f(g(6)) < i; {
	}
	defer k(k(h(1), f(g(2))), f(g(3)))
	func() (int, int) { return k(h(1), f(g(2))), f(g(3)) }()
	fmt.Println(f(g(k(h(1), f(g(2))))) + f(g(3)))
}
