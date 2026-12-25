package main

import "fmt"

type Tok struct{ K, V int }

func a() (t Tok) {
	defer func() { fmt.Println("a", t) }()
	return Tok{1, 2}
}

func b(n int) (t Tok) {
	defer func() {
		if t.K != 0 {
			fmt.Println("b", t)
		}
	}()
	switch r := n; {
	case r > 1:
		return Tok{r, 2}
	default:
		return Tok{K: 7}
	}
}

func main() { fmt.Println(a(), b(1), b(2)) }
