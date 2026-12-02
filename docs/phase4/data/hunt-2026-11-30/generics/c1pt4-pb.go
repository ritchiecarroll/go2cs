package main

import "fmt"

type Ptr[T any] = *T

type counter struct{ n int }

func (c *counter) Inc()     { c.n++ }
func (c *counter) Get() int { return c.n }

// The pointer term spelled through a generic alias, in a named constraint.
type incer[T any] interface {
	Ptr[T]
	Inc()
	Get() int
}

func bumpNamed[T any, PT incer[T]](n int) int {
	var v T
	p := PT(&v)
	for i := 0; i < n; i++ {
		p.Inc()
	}
	return p.Get()
}

// A methodless alias term (the erased branch).
func set[T any, P Ptr[T]](p P, v T) { *p = v }

// The plain methodless spelling, for contrast.
func setPlain[T any, P *T](p P, v T) { *p = v }

func main() {
	fmt.Println(bumpNamed[counter](4))
	var d counter
	set(&d, counter{9})
	fmt.Println(d.n)
	setPlain(&d, counter{5})
	fmt.Println(d.n)
}
