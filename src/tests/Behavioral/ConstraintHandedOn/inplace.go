// Constraints written in place, alike in two declarations.
package main

import (
	"fmt"
)

type IX int

func (IX) Name() string { return "x" }

func ia[T interface{ Name() string }](t T) string { return "ia" + ib(t) }
func ib[T interface{ Name() string }](t T) string { return "ib" + t.Name() }

type Y[T interface{ Name() string }] struct{ v T }

func (y Y[T]) S() string { return ia(y.v) + Z[T]{y.v}.S() }

type Z[T interface {
	Name() string
}] struct{ v T }

func (z Z[T]) S() string { return ib(z.v) + z.v.Name() }

type L[K interface {
	~int | ~string
	Name() string
}] struct{ k K }

func (l L[K]) Get(m K) string { return big(l.k, m).Name() + ia(m) }
func big[K interface {
	~int | ~string
	Name() string
}](x, y K) K {
	if x > y {
		return x
	}
	return y
}

func inPlace() { fmt.Println(ia(IX(1)), Y[IX]{2}.S(), L[IX]{3}.Get(4)) }
