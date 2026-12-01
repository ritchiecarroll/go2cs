package main

import "fmt"

// (1a) An untyped float constant reaches float32 rounded once from its exact value. tie = 1 + 2^-24 + 2^-60 is the
// float32 tie 1 + 2^-24 as a double, which rounds to even, 1; Go's single rounding gives 1 + 2^-23.
const tie = 1 + 1.0/(1<<24) + 1.0/(1<<60)

type F32 float32

func id[T ~float32 | ~float64](x T) T { return x }

func half[T ~float32 | ~float64](x T) T { return x / 2 }

func tieAs[T ~float32 | ~float64]() T { return tie }

func onlyF32[T ~float32]() T { return tie }

// (1b) A constant past 64 bits materialized as a type parameter: a literal and a named constant.
const big = 1 << 70

func bigAs[T ~float32 | ~float64]() T { return big }

func litAs[T ~float32 | ~float64]() T { return 1180591620717411303424 }

func scale[T ~float64](x T) T { return x * 2 }

// An INTEGER constant whose float32 rounding differs, in a set mixing an integer kind with float32: the integer kind
// takes it exactly, the float32 kind rounded once.
func mixed[T ~int64 | ~float32]() T { return 1<<60 + 1<<36 + 1 }

func mixedU[T ~uint64 | ~float32]() T { return 1<<63 + 1<<39 + 1 }

// A sign over the constant, and a named constant past 64 bits, in float32 slots.
const wide = 1<<70 + 1<<46 + 1

// A named untyped float constant as a type parameter: returned, converted, and an operand.
const quarter = 0.25

func quarterAs[T ~float64 | ~float32]() T { return quarter }

func quarterConv[T ~float64 | ~float32]() T { return T(quarter) }

func plusQuarter[T ~float64 | ~float32](x T) T { return x + quarter }

// A named untyped integer constant past int64 as a type parameter, returned and an operand.
const ubig = 1<<63 + 1<<39 + 1

func ubigAs[T ~uint64 | ~float64]() T { return ubig }

func plusUbig[T ~uint64 | ~float64](x T) T { return x + ubig }

func main() {
	fmt.Println("== float32 rounds a constant once")
	var f float32 = tie
	g := float32(tie)
	var nf F32 = tie
	fmt.Println(f, g, nf, f == g, id[float32](tie), half[float32](tie))
	fmt.Println(tieAs[float32](), tieAs[F32](), onlyF32[float32](), tieAs[float64]())
	fmt.Printf("%T %T\n", nf, tieAs[F32]())
	// near misses: a constant whose float64 rounds to the same float32, and float64 slots
	const easy = 0.1
	var e float32 = easy
	fmt.Println(e, tieAs[float64](), id[float64](tie))

	fmt.Println("== constants past 64 bits as a type parameter")
	fmt.Println(bigAs[float64](), bigAs[float32](), litAs[float64](), litAs[F32]())
	// near misses: an explicit float64 type argument and a 64-bit value
	fmt.Println(scale[float64](big), scale(float64(1<<62)))

	fmt.Println("== integer constants with a float32 term, and float32 slots past a bare reference")
	fmt.Println(mixed[int64](), mixed[float32](), mixedU[uint64](), mixedU[float32]())
	var e2 float32 = -tie
	var i2 float32 = wide
	fmt.Println(e2, i2)

	fmt.Println("== a named untyped float constant as a type parameter")
	fmt.Println(quarterAs[float64](), quarterAs[float32](), quarterConv[float64](), plusQuarter[float64](1))

	fmt.Println("== a named untyped integer constant past int64 as a type parameter")
	fmt.Println(ubigAs[uint64](), ubigAs[float64](), plusUbig[uint64](1), plusUbig[float64](1))
}
