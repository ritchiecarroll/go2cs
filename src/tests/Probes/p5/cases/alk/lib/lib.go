package lib

type F = func(int) string
type SF = func([2]int) [3]int
type S = []string
type M = map[string][2]int
type In = <-chan int
type Out = chan<- int
type Arr = [3]int
type PA = *[3]int
type St = struct{ A, B int }
type PS = *struct{ A int }
type G[T any] = []T
type I = interface{ Get() int }
type Er = interface{ error }
type Stringish = interface{ String() string }
type U = uint8
type R = rune
