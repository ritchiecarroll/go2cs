package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }

func next() int { return 0 }

func divMap[T Cplx](m map[string]T, b T) T {
	m["k"] /= b
	return m["k"]
}

func divCall[T Cplx](xs []T, b T) T {
	xs[next()] /= b
	return xs[0]
}

func main() {
	fmt.Println(divMap(map[string]complex128{"k": complex(1, 0)}, 0))
	fmt.Println(divCall([]complex128{complex(1, 0)}, 0))
}
