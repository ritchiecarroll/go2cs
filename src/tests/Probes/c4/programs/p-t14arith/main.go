package main

import "fmt"

type Cplx interface{ ~complex64 | ~complex128 }

func f[T interface{ ~complex128 | ~string; Cplx }](v T) T { return v*2 + 1 }

func main() { fmt.Println(f(complex(1, 0))) }
