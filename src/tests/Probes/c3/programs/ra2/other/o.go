package other

import "fmt"

type Num struct{ N int }

func (n Num) Show() string { return fmt.Sprint("num ", n.N) }

func Exported() any   { return struct{ X, Y int }{1, 2} }
func Unexported() any { return struct{ x, Y int }{1, 2} }
func Embedded() any   { return struct{ Num }{Num{5}} }
func Nested() any     { return struct{ In struct{ n int } }{struct{ n int }{5}} }
func NestedExp() any  { return struct{ In struct{ N int } }{struct{ N int }{5}} }
func Blank() any {
	return struct {
		_ int
		X int
	}{X: 1}
}
func IsUnexported(x any) (int, bool) {
	v, ok := x.(struct{ x, Y int })
	return v.x + v.Y, ok
}
func IsExported(x any) (int, bool) {
	v, ok := x.(struct{ X, Y int })
	return v.X + v.Y, ok
}
func Which(x any) string {
	switch v := x.(type) {
	case struct{ x, Y int }:
		return fmt.Sprint("low ", v.x, v.Y)
	case struct{ X, Y int }:
		return fmt.Sprint("high ", v.X, v.Y)
	case struct{ In struct{ N int } }:
		return fmt.Sprint("in ", v.In.N)
	case nil:
		return "nil"
	default:
		return "default"
	}
}
