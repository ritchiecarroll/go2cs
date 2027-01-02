// A float constant built only from literals evaluates exactly in Go and rounds once. C# evaluates the converted
// operator form one step at a time, so where a step rounds differently (1 - .999) the converter folds the
// expression to Go's value; where the steps already agree (1.5 * 2.0) the operator form is kept.

package main

import (
	"fmt"
	"math"
)

func main() {
	q := []float64{0, 1 - .999, 1 - .99, 1 - .95}
	x := 0.1 + 0.2
	y := 1.5 * 2.0
	z := 7/2 + .5
	var f float32 = 0.1 + 0.2
	w := (1 - .999) * 1000
	fmt.Println(q, x, y, z, f, w)
	fmt.Println(q[1] == 0.001, x == 0.3, w == 1, y == 3, z == 3.5)

	// An operation that Go defines for integers alone is exact in C# too; the float steps around it round.
	var s1 float32 = 0.1 * (1 << 3) * 0.3
	s2 := float32(1 + 1.0/(1<<24) + 1.0/(1<<60))
	var r float32 = 0.1 * (17 % 9) * 0.3
	var a float32 = 0.1 * (12 &^ 4) * 0.3
	d := 0.1 * (6 >> 1)
	k := 1.5 * (1 << 3)
	var c float32 = 1.0 / (1 << 24)
	fmt.Println(s1, s2, r, a, d, k, c)

	zeroSigns()
	wholeNumbers()
}

const (
	tiny                = -1e-60
	tinyTyped   float64 = -1e-60
	zeroTyped   float32 = 0
	minusTwo    degrees = -2
	exactQuarts         = 0.25
)

type degrees float32

type point struct{ x, y float32 }

func rounded() float32 { return tiny }

// zeroSigns prints constants that are zero after Go rounds them to their type. Go's constant has no negative zero,
// where a product, a quotient or a conversion at run time gives one.
func zeroSigns() {
	product, quotient := float32(0)*-1.5, float64(0)/-2
	named := zeroTyped * -3
	fmt.Println(product, quotient, named, math.Signbit(quotient))
	fmt.Println(float32(tinyTyped), float32(tiny), rounded(), point{tiny, -1e-60}, float32(1e-30)*float32(-1e-30))

	var held any = degrees(0) * minusTwo
	var slot float32 = tiny
	fmt.Printf("%T %v %v %v\n", held, held, slot, complex64(complex(tiny, tiny)))

	// The same operations on variables keep the sign that Go gives them.
	zero := float32(0)
	fmt.Println(zero*-1.5, zero/-2, float32(tinyTyped*float64(exactQuarts)), -zero)
}

// wholeNumbers gives a float32 whole constants whose operands it does not hold: 2^24+1 is the first such number. Go
// evaluates the expression on integers and rounds the result once.
func wholeNumbers() {
	var sum float32 = 16777217 - 7
	quotient := float32(3)
	quotient /= -7 + 16777217
	fmt.Println(sum, quotient, sum == 16777217-7, []float32{16777217 * 3, 1<<24 + 1 - 7})

	parts := complex64(complex(16777217-7, 5-16777217))
	var slot complex64 = complex(16777217-7, 5-16777217)
	fmt.Println(parts, slot)

	// These need no fold: the steps are exact, a quotient of integers is an integer, and float64 holds the numbers.
	var half, wide = float32(7 / 2), float64(16777217 - 7)
	half += 1024 - 1
	fmt.Println(half, wide)
}
