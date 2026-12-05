package main

import "fmt"

// Embedded fields named after C# keywords are declared with the '@' escape (`@base`), so every member access
// the converter writes for a promoted method has to spell them the same way.

type base struct{ n int }

func (b *base) Inc() int { b.n++; return b.n }

type object struct{ n int }

func (b *object) IncO() int { b.n++; return b.n }

type event struct{ n int }

func (b *event) IncE() int { b.n++; return b.n }

type params struct{ n int }

func (b *params) IncP() int { b.n++; return b.n }

type operator struct{ n int }

func (b *operator) IncR() int { b.n++; return b.n }

type checked struct{ n int }

func (b *checked) IncC() int { b.n++; return b.n }

type string struct{ n int }

func (b *string) IncS() int { b.n++; return b.n }

type Lexer struct {
	base
	object
	event
	params
	operator
	checked
	string
}

// A pointer-receiver method promoted through each value embed, called on the receiver.
func (l *Lexer) all() int {
	return l.Inc() + l.IncO() + l.IncE() + l.IncP() + l.IncR() + l.IncC() + l.IncS()
}

// The same calls on a value receiver, which works on its copy.
func (l Lexer) viaValue() int { return l.Inc() + l.IncS() }

type mid struct{ Lexer }

func main() {
	var l Lexer
	fmt.Println("local:", l.Inc(), l.IncO(), l.IncE(), l.IncP(), l.IncR(), l.IncC(), l.IncS())
	fmt.Println("recv:", l.all())
	fmt.Println("value:", l.viaValue(), l.base.n)

	var arr [2]Lexer
	fmt.Println("arr:", arr[1].Inc(), arr[1].IncS())

	var m mid
	fmt.Println("two hops:", m.Inc(), m.IncO(), m.IncS())

	p := &Lexer{}
	fmt.Println("ptr:", p.Inc(), p.IncE())
}
