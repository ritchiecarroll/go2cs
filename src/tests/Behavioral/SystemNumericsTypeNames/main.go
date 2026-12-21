// System.Numerics type-name guard: every converted project carries a global `using System.Numerics;`, and the
// package's own GoImplement records are emitted at file scope beside `using static <pkg>_package;`, so a Go type
// named like a System.Numerics type (Vector, Complex, Quaternion, ...) was ambiguous there (CS0104), exactly as a
// type named like a System type (String, Buffer) already was. gonum's mat.Vector and prometheus common/model's
// Vector are the real cases.
package main

import "fmt"

// Vector is a pair of coordinates.
type Vector struct {
	X, Y float64
}

func (v Vector) String() string { return fmt.Sprintf("(%g, %g)", v.X, v.Y) }

// Complex is a named number, a name System.Numerics also declares.
type Complex int

func (c Complex) String() string { return fmt.Sprintf("c%d", int(c)) }

// Quaternion is a four-part value.
type Quaternion struct {
	W, X, Y, Z float64
}

func (q *Quaternion) String() string { return fmt.Sprintf("q(%g)", q.W) }

func main() {
	var s fmt.Stringer = Vector{1, 2}
	fmt.Println(s)

	s = Complex(7)
	fmt.Println(s)

	s = &Quaternion{W: 3}
	fmt.Println(s)
}
