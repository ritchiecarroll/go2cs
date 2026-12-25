package main

import "fmt"

const tenth = 0.1
const n = 2
const two = 2 + 0i

func main() {
	const c complex128 = 0.3i
	const c1 = 0.3i
	fmt.Println(c == complex(0, tenth*3))
	fmt.Println(complex128(c1) == complex(0, tenth*3))
	fmt.Println(4.9e-324i == 5e-324i)
	fmt.Println(c == complex(0, 0.1+0.2))
	fmt.Println(complex(tenth*3, 0) == 0.3)
	fmt.Println(tenth*3 == 0.3+0i, tenth == 0.1+0i, c1 == tenth, n == c1, n == two, two == n, two == c, c != two, tenth*3 == c)
	fmt.Println(complex64(0.1i) == complex(0, tenth))
}
