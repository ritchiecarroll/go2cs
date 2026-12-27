package main

import (
	"fmt"

	"ForeignTermMethodConstraint/arr"
	"ForeignTermMethodConstraint/dec"
	"ForeignTermMethodConstraint/num"
)

// A type of a package that does not know the constraint: num.Num under dec's, num.Day under this package's.
type column[T interface {
	dec.Wides
	dec.Number[T]
}] struct {
	values []T
	scale  int32
}

func (c *column[T]) Sum() T {
	var sum T
	for _, v := range c.values {
		sum = sum.Add(v)
	}
	return sum
}

func (c *column[T]) Text(i int) string { return c.values[i].ToString(c.scale) }

type days[T interface {
	num.Day | ~int64
	Text() string
}] struct{ values []T }

type stamp int64

func (s stamp) Text() string { return fmt.Sprint("stamp ", int64(s)) }

func (d days[T]) All() (all []string) {
	for _, v := range d.values {
		all = append(all, v.Text())
	}
	return
}

func apply[T interface {
	dec.Wides
	dec.Number[T]
}](a T, bs ...T) T {
	add := a.Add
	for _, b := range bs {
		add(b)
		a = T.Add(a, b)
	}
	return a
}

// total uses the operators of the terms beside their method.
func total[T interface {
	num.Day | ~int64
	Text() string
}](values ...T) (sum T, text string) {
	for _, v := range values {
		if v > sum {
			sum += v * 2
		}
	}
	return sum, sum.Text() + fmt.Sprint(int64(sum)+1)
}

type texter interface {
	num.Day | stamp
	Text() string
}

type shelf[T texter] struct{ items map[T]string }

func (s *shelf[T]) Put(v T) { s.items[v] = v.Text() }

func (s *shelf[T]) Has(v T) bool { _, ok := s.items[v]; return ok && v == v+0 }

func third() {
	fmt.Println(total[num.Day](1, 2, 3))
	fmt.Println(total(stamp(3), 9))
	s, d := shelf[stamp]{map[stamp]string{}}, shelf[num.Day]{map[num.Day]string{}}
	s.Put(4)
	d.Put(5)
	fmt.Println(s, d, s.Has(4), d.Has(4))
	a := &column[dec.D32]{[]dec.D32{1, 2, 3}, 2}
	b := &column[dec.Wide]{[]dec.Wide{num.New(10), num.New(20)}, 3}
	c := column[num.Num]{[]num.Num{num.New(7)}, 0}
	fmt.Println(a.Sum(), a.Text(1), b.Sum(), b.Text(0), c.Text(0))
	fmt.Println(days[num.Day]{[]num.Day{4, 5}}.All(), days[stamp]{[]stamp{6}}.All())
	fmt.Println(dec.Max(dec.D32(4), 3), dec.Max(num.New(1), num.New(2)), apply(num.New(1), num.New(5)), apply(dec.D32(1), 2, 3))
	fmt.Println(dec.Print(dec.D32(1)), dec.PrintTwice(num.New(2)), dec.PrintTwice(dec.D32(3)), dec.Keep(num.New(4)), dec.Keep(dec.D32(5)))
	days := arr.NewDays(1, 2)
	fmt.Println(days.Text(), days.At(1), arr.NewWeeks(num.Week{1, 2}).Text())
	built := arr.NewDayBuilder()
	built.Append(3)
	fmt.Println(built.Last(), built.Text() == "")
}
