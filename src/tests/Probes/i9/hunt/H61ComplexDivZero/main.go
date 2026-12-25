package main

import (
	"fmt"
	"math"
)

func main() {
	var z complex128
	one := complex(1, 0)
	fmt.Println(one/z, complex(0, 1)/z, complex(1, 1)/z, z/z)
	inf := complex(math.Inf(1), 0)
	fmt.Println(one/inf, inf/one, inf*z)
	var z64 complex64
	fmt.Println(complex64(one)/z64)
	a := complex(1e308, 1e308)
	b := complex(1e308, 1e308)
	fmt.Println(a / b)
	c := complex(1, 2)
	d := complex(3, 4)
	fmt.Println(c/d, c*d)
}
