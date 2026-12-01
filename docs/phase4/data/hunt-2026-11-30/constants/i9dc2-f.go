package main

import "fmt"

const ubig = 1<<63 + 1<<39 + 1
const ibig = 1<<60 + 1<<36 + 1
const neg = -(1<<60 + 1<<36 + 1)

type U64 uint64
type F32 float32

func genUN[T ~uint64 | ~float32]() T            { return ubig }
func genNeg[T ~int64 | ~float32]() T            { return neg }
func genNegLit[T ~int64 | ~float32]() T         { return -(1<<60 + 1<<36 + 1) }
func genMix[T ~int64 | ~float32 | ~float64]() T { return ibig }
func genSub[T ~int64 | ~float32](x T) T         { return x - ibig }
func genVar[T ~int64 | ~float32]() T            { var v T = ibig; return v }
func genConvT[T ~int64 | ~float32]() T          { return T(ibig) }
func genSmall[T ~int32 | ~float32]() T          { return 1<<24 + 1 }

func main() {
	fmt.Println(genUN[uint64](), genUN[U64](), genUN[float32]())
	fmt.Println(genNeg[int64](), genNeg[float32](), genNegLit[int64](), genNegLit[F32]())
	fmt.Println(genMix[int64](), genMix[float32](), genMix[float64]())
	fmt.Println(genSub[int64](0), genVar[int64](), genConvT[int64](), genConvT[float32]())
	fmt.Println(genSmall[int32](), genSmall[float32]())
}
