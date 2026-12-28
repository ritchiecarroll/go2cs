package lib

// The types below are named by nothing but the methods that their exported outer structs promote.
type builder struct{ days []int }

func (b *builder) Append(v int) *builder {
	b.days = append(b.days, v)
	return b
}

func (b *builder) Len() int { return len(b.days) }

// DayBuilder promotes Append, whose result is the unexported type itself.
type DayBuilder struct{ *builder }

func NewDayBuilder() DayBuilder { return DayBuilder{&builder{}} }

type unit int

func (u unit) Text() string { return "unit " + string(rune('0'+int(u))) }

type inner struct{ n int }

func (i inner) With(n int) inner { return inner{n} }

func (i inner) Unit() unit { return unit(i.n) }

func (i *inner) Set(u unit) { i.n = int(u) }

type middle struct{ inner }

// Value promotes inner's methods from two levels down.
type Value struct{ middle }

type list []int

func (l list) With(v int) list { return append(l, v) }

// List embeds a defined slice.
type List struct{ list }

type pile[T any] struct{ items []T }

func (p *pile[T]) Push(v T) *pile[T] {
	p.items = append(p.items, v)
	return p
}

func (p *pile[T]) Top() (T, option[T]) {
	return p.items[len(p.items)-1], option[T]{p.items}
}

type option[T any] struct{ Items []T }

// Words embeds an instance of an unexported generic, Pile the generic itself.
type Words struct{ *pile[string] }

func NewWords() Words { return Words{&pile[string]{}} }

type Pile[T any] struct{ pile[T] }
