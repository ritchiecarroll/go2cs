package lib

import "fmt"

type Int int

func (i Int) Name() string { return fmt.Sprint("lib.Int ", int(i)) }

type List []Int

func (l List) Name() string { return fmt.Sprint("lib.List ", len(l)) }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) Name() string { return fmt.Sprint("lib.Pair ", p.Key, p.Val) }

func (p *Pair[K, V]) Ptr() string { return "*lib.Pair" }

type Vec[T any] []T

func (v Vec[T]) Name() string { return fmt.Sprint("lib.Vec ", len(v)) }
