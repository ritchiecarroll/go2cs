package main

import "fmt"

type P struct{ n int }

func (p *P) Show() string { return fmt.Sprint("P", p.n) }

type PP *P

type Shower interface{ Show() string }

// A conversion of a pointer PARAMETER converts the pointer: each of these boxes or wraps the
// pointer itself, never a copy of the struct it points to.
func toAny(v *P) any                  { return any(v) }
func toAnyParen(v *P) any             { return any((v)) }
func toEmptyLiteral(v *P) interface{} { return interface{}(v) }
func toNamed(v *P) PP                 { return PP(v) }
func toShower(v *P) Shower            { return Shower(v) }

func bump(v *P) int {
	v.n++
	return any(v).(*P).n
}

func describe[T any](v *T) string {
	if s, ok := any(v).(fmt.Stringer); ok {
		return s.String()
	}
	return "plain"
}

func store[T any](v *T) []any { return []any{v, any(v)} }

func (p P) String() string { return fmt.Sprint("p", p.n) }

// A pointer RECEIVER converts as its pointer too, parenthesised or not.
func (p *P) Ask() string {
	p.n++
	if s, ok := any(p).(fmt.Stringer); ok {
		return s.String()
	}
	return "none"
}

func (p *P) Self() any      { p.n++; return interface{}(p) }
func (p *P) SelfParen() any { return interface{}((p)) }
func (p *P) AnyParen() any  { return any((p)) }
func toNamedParen(v *P) PP  { v.n++; return PP((v)) }

func main() {
	p := &P{3}
	q, ok := toAny(p).(*P)
	fmt.Println(ok, q == p)
	fmt.Println(toAnyParen(p).(*P) == p, toEmptyLiteral(p).(*P) == p)
	fmt.Println((*P)(toNamed(p)) == p, toShower(p).Show())

	// The boxed value aliases p: a later write through p is visible through the interface.
	a := toEmptyLiteral(p)
	p.n = 9
	fmt.Println(a.(*P).n)
	n := bump(p)
	fmt.Println(n, p.n)

	// A nil pointer parameter boxes as a typed nil, never as Go's nil interface.
	var np *P
	fmt.Println(toAny(np) == nil, toAny(np).(*P) == nil, toEmptyLiteral(np) == nil)

	fmt.Println(describe(p), describe(new(int)))
	s := store(p)
	fmt.Println(s[0] == s[1], s[0].(*P) == p)

	// Converting a LOCAL pointer through the empty literal keeps the pointer too.
	r := &P{5}
	b := interface{}(r)
	r.n = 6
	fmt.Println(b.(*P).n)

	// A pointer receiver, and a parenthesised pointer handed to a named pointer type.
	rc := &P{1}
	fmt.Println(rc.Ask(), rc.Self().(*P) == rc, rc.SelfParen().(*P) == rc, rc.AnyParen().(*P) == rc)
	fmt.Println(rc.n)
	fmt.Println((*P)(toNamedParen(rc)) == rc)
	fmt.Println(rc.n)

	// An untyped constant converted through the empty interface literal boxes at its default type,
	// exactly as any(7) does: int, float64, rune.
	x := interface{}(7)
	_, isInt := x.(int)
	y := interface{}(2.5)
	_, isFloat := y.(float64)
	z := interface{}('a')
	_, isRune := z.(rune)
	fmt.Println(isInt, isFloat, isRune, x == any(7))
}
