package lib

type Hash func([]byte) [4]byte
type Gen[T any] func(T) (T, [2]int)
type Over func() Hash
type Twice Hash
type Cb[T any] func(cb func(T) [2]int)
type N func(a [3]int, b [2]int)
type R3 func() [2][3]int

func Sum(b []byte) [4]byte      { return [4]byte{1} }
func MakeOver() Hash            { return Sum }
func Id[T any](v T) (T, [2]int) { return v, [2]int{} }
func Gm[T any](a T, b [2]int)   {}
func Pair[T any]() [2]T         { return [2]T{} }
