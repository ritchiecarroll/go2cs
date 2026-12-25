// R9: a value-receiver method value on a func-typed parameter binds the receiver when it is evaluated in Go; the C#
// reads the parameter late, so a later assignment shows through. A func-typed local is correct.
package main

import "fmt"

type NF func() int

func (f NF) Peek() int { return f() }

func param(v NF) {
	peek := v.Peek
	v = func() int { return 2 }
	fmt.Println("param", peek(), v()) // Go: 1 2
}

func main() { param(func() int { return 1 }) }
