// Package num holds number types that know nothing of the constraints they meet.
package num

import "strconv"

type Num struct{ hi, lo int64 }

func New(v int64) Num         { return Num{0, v} }
func (n Num) Add(o Num) Num   { return Num{n.hi + o.hi, n.lo + o.lo} }
func (n Num) Less(o Num) bool { return n.lo < o.lo }
func (n Num) ToString(s int32) string {
	return strconv.FormatInt(n.lo, 10) + "e-" + strconv.Itoa(int(s))
}

type Day int32

func (d Day) Text() string { return "day " + strconv.Itoa(int(d)) }

type Week struct{ Days, Weeks int }

func (w Week) Text() string    { return "week " + strconv.Itoa(w.Weeks) + "+" + strconv.Itoa(w.Days) }
func (w Week) Next(n int) Week { return Week{w.Days, w.Weeks + n} }
func (d Day) Next(n int) Day   { return d + Day(n) }

type Steps interface{ Day | Week }

// Stepper constrains nothing in this package.
type Stepper[T Steps] interface {
	Next(int) T
	Text() string
}
