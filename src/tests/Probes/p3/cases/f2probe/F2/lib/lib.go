package lib

import "fmt"

type Agg interface{ Mark() string }

type List[T any] []T

func (l List[T]) Mark() string { return fmt.Sprint("list", len(l)) }

type Table[K comparable, V any] map[K]V

func (t Table[K, V]) Mark() string { return fmt.Sprint("table", len(t)) }



type Vec[T any] [2]T

func (v Vec[T]) Mark() string { return "vec" }

type Pipe[T any] chan T

func (p Pipe[T]) Mark() string { return fmt.Sprint("pipe", cap(p)) }

type Fn[T any] func(T) T

func (f Fn[T]) Mark() string { return "fn" }
