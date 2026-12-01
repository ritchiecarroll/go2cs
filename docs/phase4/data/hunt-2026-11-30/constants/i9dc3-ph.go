package main

import "fmt"

const ubig = 1<<63 + 1<<39 + 1
const maxi = 1<<63 - 1
const nbig = -(1 << 63) - 1<<40
const tu uint64 = 1<<63 + 1<<39 + 1
const (
	u0 = 1<<63 + iota<<39
	u1
)

type Num interface{ ~uint64 | ~float64 }

func local[T Num]() T               { var y T = ubig; y += ubig - ubig; return y }
func eq[T Num](x T) bool            { return x == ubig }
func mul[T Num](x T) T              { return x * (ubig >> 62) }
func plus1[T Num]() T               { return ubig + 1 }
func typed[T Num]() T               { return T(tu) }
func atMax[T Num]() T               { return maxi }
func iotas[T Num]() T               { return u1 }
func take[T Num](x T) T             { return x }
func arg[T Num]() T                 { return take[T](ubig) }
func neg[T ~float64 | ~float32]() T { return nbig }
func sl[T Num]() []T                { return []T{ubig, maxi} }

type Box[T Num] struct{ v T }

func boxed[T Num]() Box[T] { return Box[T]{v: ubig} }

func main() {
	fmt.Println(local[uint64](), local[float64]())
	fmt.Println(eq[uint64](ubig), eq[float64](ubig), mul[uint64](3), mul[float64](3))
	fmt.Println(plus1[uint64](), plus1[float64](), typed[uint64](), typed[float64]())
	fmt.Println(atMax[uint64](), atMax[float64](), iotas[uint64](), iotas[float64]())
	fmt.Println(arg[uint64](), arg[float64](), neg[float64](), neg[float32]())
	fmt.Println(sl[uint64](), sl[float64](), boxed[uint64]().v, boxed[float64]().v)
}
