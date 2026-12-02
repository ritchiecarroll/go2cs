package main

import "fmt"

type Ptr[T any] = *T

type counter struct{ n int }

func (c *counter) Inc()     { c.n++ }
func (c *counter) Get() int { return c.n }

type intPtr = *counter

// The pointer term spelled through a generic alias, inline.
func bump[T any, PT interface {
	Ptr[T]
	Inc()
}](v *T) {
	PT(v).Inc()
}

// The same in a named constraint.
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

// The plain spelling, for contrast.
func bumpPlain[T any, PT interface {
	*T
	Inc()
}](v *T) {
	PT(v).Inc()
}

// A methodless alias term (the erased branch).
func set[T any, P Ptr[T]](p P, v T) { *p = v }

func main() {
	var c counter
	bump(&c)
	bump[counter](&c)
	bumpPlain(&c)
	fmt.Println(c.n, bumpNamed[counter](4))
	var d counter
	set(&d, counter{9})
	intPtr(&d).Inc()
	fmt.Println(d.n)
}
