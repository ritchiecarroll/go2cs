package main

import "fmt"

type counter struct{ n int }

func (c *counter) Inc() { c.n++ }

type Ptr[T any] = *T
type Again[T any] = Ptr[T]
type Second[A, B any] = *B

// An alias of an alias of the pointer.
func viaAgain[T any, PT interface {
	Again[T]
	Inc()
}](v *T) {
	PT(v).Inc()
}

// An alias that takes the pointee from its second parameter.
func viaSecond[T any, PT interface {
	Second[string, T]
	Inc()
}](v *T) {
	PT(v).Inc()
}

// The approximate spelling of the alias term.
func viaTilde[T any, PT interface {
	~Ptr[T]
	Inc()
}](v *T) {
	PT(v).Inc()
}

// The approximate spelling written plainly, for comparison.
func viaTildePlain[T any, PT interface {
	~*T
	Inc()
}](v *T) {
	PT(v).Inc()
}

func getTildePlain[T any, P ~*T](p P) T { return *p }

// Methodless parameters through the same aliases.
func setAgain[T any, P Again[T]](p P, v T)           { *p = v }
func setSecond[T any, P Second[string, T]](p P, v T) { *p = v }
func getTilde[T any, P ~Ptr[T]](p P) T               { return *p }

func main() {
	c := &counter{}
	viaAgain(c)
	viaSecond(c)
	viaTilde[counter, *counter](c)
	viaTildePlain[counter, *counter](c)
	x := 1
	setAgain(&x, 5)
	fmt.Println(c.n, x)
	setSecond(&x, 7)
	fmt.Println(getTilde(&x), getTildePlain(&x))
}
