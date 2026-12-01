package main

import "fmt"

type NA [2]int
type NS struct{ a NA }

func b8() (_ NA, n int)    { n = 1; return }
func b9() (_ NS, n int)    { n = 1; return }
func named() (r NA, n int) { n = 1; return }

func main() {
	var x NA
	fmt.Println(x, len(x))
	a, n := b8()
	fmt.Println(a, len(a), n)
	a[1] = 5
	fmt.Println(a)
	s, _ := b9()
	fmt.Println(s)
	r, _ := named()
	fmt.Println(r)
}
