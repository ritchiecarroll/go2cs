package main

import "fmt"

const tie = 1 + 1.0/(1<<24) + 1.0/(1<<60)
const tie2 = tie
const neg = -tie
const scaled = tie * 3
const wide = 1<<70 + 1<<46 + 1
const ibig = 1<<60 + 1<<36 + 1

type F32 float32

type S struct {
	f float32
	n F32
}

func take(f float32) float32 { return f }
func ret() float32           { return tie }
func retN() F32              { return tie }
func two() (float32, int)    { return tie, 1 }

var pf float32 = tie
var pfe float32 = tie + 0
var ps = S{tie, tie}

func gen[T ~float32 | ~float64]() T      { return tie + 0 }
func genConv[T ~float32 | ~float64]() T  { return T(tie) }
func genWide[T ~float32 | ~float64]() T  { return wide }
func genMul[T ~float32 | ~float64](x T) T { return x * tie }
func genInt[T ~int64 | ~float32]() T     { return ibig }

func main() {
	// bare references in float32 slots
	var a float32 = tie2
	b := take(tie)
	c := []float32{tie, tie2}
	d := map[string]float32{"k": tie}
	s := S{f: tie, n: tie}
	var x float32 = 1
	x = tie
	y := x * tie
	z := x + tie - 1
	ch := make(chan float32, 1)
	ch <- tie
	t1, _ := two()
	fmt.Println(a, b, c, d, s, x, y, z, <-ch, t1, ret(), retN(), pf, ps, x == tie, tie == x)
	switch x {
	case tie:
		fmt.Println("case tie")
	default:
		fmt.Println("case default")
	}

	// expressions over the constant
	var e1 float32 = tie + 0
	var e2 float32 = -tie
	var e3 float32 = neg
	var e4 float32 = scaled
	var e5 float32 = tie * 3
	e6 := float32(tie * 1)
	var e7 float32 = (tie)
	e8 := float32(1 + 1.0/(1<<24) + 1.0/(1<<60))
	var e9 float32 = 1.00000005960464477625694125772
	fmt.Println(e1, e2, e3, e4, e5, e6, e7, e8, e9, pfe)

	// a local constant used only as float32
	const lt = 1 + 1.0/(1<<24) + 1.0/(1<<60)
	var l1 float32 = lt
	const ltyped float32 = tie
	fmt.Println(l1, ltyped, take(lt))

	// integers and wide constants
	var i1 float32 = ibig
	var i2 float32 = wide
	i3 := float32(wide)
	fmt.Println(i1, i2, i3)

	// generics
	fmt.Println(gen[float32](), gen[F32](), gen[float64](), genConv[float32](), genConv[float64]())
	fmt.Println(genWide[float32](), genWide[float64](), genMul[float32](1), genMul(F32(1)), genMul(1.0))
	fmt.Println(genInt[float32](), genInt[int64]())

	// float64 and complex slots keep the double
	var f64 float64 = tie
	var c64 complex64 = tie
	fmt.Println(f64, c64, float64(float32(tie)))
}
