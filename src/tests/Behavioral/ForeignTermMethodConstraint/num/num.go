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
