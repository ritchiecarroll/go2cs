package main

import "fmt"

// F7: a thunk parameter ᴛ1 beside a statement temp ᴛ1 of the enclosing scope.
func f7() {
	fmt.Println(g())
	x := 7
	defer fmt.Println("F7", x)
}

// F8: an expression switch's nested tag temp beside a type switch's label temps.
func f8(x, a, b any) {
	switch x.(type) {
	case error, fmt.Stringer, fmt.Formatter:
		switch a {
		case 1, str("p"):
			switch b {
			case 2, str("q"):
				fmt.Println("F8")
			}
		}
	}
}

func second() {
	f7()
	f8(str("s"), str("p"), str("q"))
}
