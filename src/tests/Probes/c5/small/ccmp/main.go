package main

import "fmt"

const (
	x    = 0.01
	xi   = 0.01i
	xc   = complex(0, x)
	n    = 2
	big  = 1e300
	c128 complex128 = 0.01i
)

type C complex128

const cc C = 1 + 2i

func main() {
	fmt.Println(xi == xc, xi != complex(0, x), xi == 0.01i, complex(1, x) == 1+xi, 2+0i == n, n == 2+0i)
	fmt.Println(imag(xi) == x, real(xc) != 0, xi == c128, c128 != xc, cc == 1+2i, cc != xi, cc == C(xc))
	fmt.Println(0.1+0.2 == 0.3, x*3 == 0.03, xi*3 == 0.03i, big*big/big == big, xi*xi == -0.0001)
	const same = xi == complex(0, x)
	var b bool = xi != xc
	if same && !b && !(xi == 1) {
		fmt.Println("same", same, b)
	}
	switch {
	case xi == xc:
		fmt.Println("case")
	}
	for i := 0; xi == xc && i < 1; i++ {
		fmt.Println("loop")
	}
	switch xi {
	case xc:
		fmt.Println("tag")
	}
}
