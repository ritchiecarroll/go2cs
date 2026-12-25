package lib

type Holder struct {
	A [3]int
	P *[3]int
	S [][3]int
	M map[string][3]int
	C chan [3]int
}

var V [3]int
var VS [][3]int
var VM map[string][3]int

func Arr() [3]int         { return [3]int{1, 2, 3} }
func Zero() (r [3]int)    { return }
func Ptr() *[3]int        { return new([3]int) }
func NilPtr() *[3]int     { return nil }
func Slice() [][3]int     { return [][3]int{{1}} }
func Empty() [][3]int     { return [][3]int{} }
func Made(n int) [][3]int { return make([][3]int, n) }
func Nil() [][3]int       { return nil }
func Map() map[string][3]int {
	return map[string][3]int{}
}
func Chan() chan [3]int { return make(chan [3]int, 1) }
func Any() any          { return [3]int{} }
func AnySlice() any     { return [][3]int{} }
func AnyPtr() any       { return new([3]int) }
func AnyMap() any       { return map[string][3]int{} }
func Is3(v any) (bool, bool) {
	_, a := v.([3]int)
	_, b := v.([4]int)
	return a, b
}
func Zero3[T any]() T { var z T; return z }
