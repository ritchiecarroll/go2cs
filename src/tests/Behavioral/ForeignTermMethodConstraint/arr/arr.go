// Package arr keeps its generics over another package's constraint unexported, and gives out their instances.
package arr

import "ForeignTermMethodConstraint/num"

type base[T interface {
	num.Steps
	num.Stepper[T]
}] struct{ vs []T }

func newBase[T interface {
	num.Steps
	num.Stepper[T]
}](vs ...T) *base[T] {
	return &base[T]{vs}
}

func (b *base[T]) At(i int) T { return b.vs[i].Next(0) }

func (b *base[T]) Text() (s string) {
	for _, v := range b.vs {
		s += v.Next(1).Text() + ";"
	}
	return
}

type Days = base[num.Day]

var NewDays = newBase[num.Day]

func NewWeeks(vs ...num.Week) *base[num.Week] { return newBase(vs...) }

type builder[T interface {
	num.Steps
	num.Stepper[T]
}] struct {
	Days
	last T
}

func (b *builder[T]) Append(v T) { b.last = v.Next(10) }
func (b *builder[T]) Last() T    { return b.last }

type DayBuilder struct{ *builder[num.Day] }

func NewDayBuilder() DayBuilder { return DayBuilder{&builder[num.Day]{}} }
