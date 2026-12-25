package main

import "fmt"

type Arr interface{ ~[3]int }
type D3 [3]int
type N struct {
	a [3]int
	n int
}

func genWholeFirst[P Arr](x, y P) (P, P) { x, y, x[1] = y, x, 5; return x, y }
func genElemFirst[P Arr](x, y P) (P, P)  { x[1], x, y = 5, y, x; return x, y }
func genTwo[P Arr](x, y P) P             { x, x[1] = y, 5; return x }
func genOwn[P Arr](x P) P                { x, x[1] = x, 5; return x }
func genInt[P Arr](x P) (P, int)         { n := 0; x[1], n = 5, x[1]; return x, n }

func wholeFirst(x, y [3]int) ([3]int, [3]int) { x, y, x[1] = y, x, 5; return x, y }
func elemFirst(x, y [3]int) ([3]int, [3]int)  { x[1], x, y = 5, y, x; return x, y }
func two(x, y [3]int) [3]int                  { x, x[1] = y, 5; return x }
func named(x, y D3) D3                        { x, x[1] = y, 5; return x }
func field(x, y N) N                          { x, x.a[1], x.n = y, 5, 6; return x }
func fieldFirst(x, y N) (N, N)                { x.a[1], x, y = 5, y, x; return x, y }
func plain(x, y struct{ a, b int }) struct{ a, b int } {
	x, x.a = y, 5
	return x
}
func inner(x [2][2]int) [2][2]int { x[0], x[0][1] = x[1], 5; return x }
func innerField(x [2]N) [2]N      { x[0], x[0].n = x[1], 5; return x }

func main() {
	a, b := [3]int{1, 2, 3}, [3]int{7, 8, 9}
	fmt.Println(genWholeFirst(a, b))
	fmt.Println(genElemFirst(a, b))
	fmt.Println(genTwo(a, b), genTwo(D3(a), D3(b)), genOwn(a))
	fmt.Println(genInt(a))
	fmt.Println(wholeFirst(a, b))
	fmt.Println(elemFirst(a, b))
	fmt.Println(two(a, b), named(a, b), field(N{a, 1}, N{b, 2}))
	fmt.Println(fieldFirst(N{a, 1}, N{b, 2}))
	fmt.Println(plain(struct{ a, b int }{1, 2}, struct{ a, b int }{3, 4}))
	fmt.Println(inner([2][2]int{{1, 2}, {3, 4}}), innerField([2]N{{a, 1}, {b, 2}}))
}
