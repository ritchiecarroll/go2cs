// Go compares two constants exactly, complex ones included. C# compares what the converter emits: a call of complex
// computes its arguments in double, and a named untyped constant beside a literal has two == operators to choose from.
package main

import "fmt"

const (
	x     = 0.01
	tenth = 0.1
	n     = 2
	two   = 2 + 0i
	xi    = 0.01i
	xc    = complex(0, x)

	small   = 5e-324i
	smaller = 4.9e-324i
)

const typed complex128 = 0.3i

type C complex128

const cc C = 1 + 2i

func main() {
	// two untyped constants
	fmt.Println(xi == xc, xi != complex(0, x), xi == 0.01i, complex(1, x) == 1+xi, xi*3 == 0.03i, xi*xi == -0.0001)
	fmt.Println(4.9e-324i == 5e-324i, small == smaller, complex(tenth*3, 0) == 0.3, tenth*3 == 0.3+0i, imag(xi) == x)

	// a complex constant beside an integer or a float one
	fmt.Println(n == xi, xi == n, n == two, two != n, 2+0i == n, tenth == 0.1+0i, xi == tenth)

	// a typed constant on one side
	fmt.Println(typed == complex(0, tenth*3), typed != complex(0, 0.1+0.2), complex64(0.1i) == complex(0, tenth))
	fmt.Println(xi == typed, typed != xc, two == typed, cc == 1+2i, cc != xi, cc == C(complex(1, n)), tenth*3 == typed)

	fmt.Println(C(complex(1, tenth*3)) == 1+0.3i, complex128(tenth*3) == 0.3+0i, C(tenth*3) == 0.3, complex128((complex(tenth*3, 0))) != 0.3)

	const same = xi == complex(0, x)
	var differ bool = xi != xc

	if same && !differ && !(xi == 1) {
		fmt.Println("same")
	}

	switch {
	case xi == complex(0, x):
		fmt.Println("case")
	}

	// a variable is compared at run time, in both languages
	v := typed
	fmt.Println(v == 0.3i, v == typed, v == xi)
}
