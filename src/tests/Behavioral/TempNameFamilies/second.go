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

// F10: two return conversions in one function, the first nested in an if and the second after it
// (k8s.io/apimachinery pkg/api/resource Quantity.AsScale). A nested C# local may not share a name
// with an enclosing-block local declared later, so the two must not both be ᴛ1, ᴛ2.
func f10(b bool) (fmt.Stringer, bool) {
	if b {
		return mkStr()
	}
	return mkStr()
}

func second() {
	f7()
	f8(str("s"), str("p"), str("q"))
	fmt.Println(f10(true))
	fmt.Println(f10(false))
}
