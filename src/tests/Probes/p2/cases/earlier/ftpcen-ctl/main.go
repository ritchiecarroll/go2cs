package main

import "fmt"

type F0 func() int

func a[F ~func() int](f F) int             { return f() }
func b[F interface{ func() int }](f F) int { return f() }
func c[F interface {
	~func() int
	M()
}](f F) int                                   { return f() + 0 }
func d[F func() int | func(int) int](f F) any { return any(f) }
func e[F int | func()](f F) any               { return any(f) }

type Box[F ~func() int] struct{ f F }

func (bx Box[F]) call() int { return bx.f() }

func main() {
	fmt.Println(a(func() int { return 1 }), b(func() int { return 2 }))
	fmt.Println(d(func() int { return 0 }) != nil, e(5))
	fmt.Println(Box[F0]{f: func() int { return 4 }}.call())
}
