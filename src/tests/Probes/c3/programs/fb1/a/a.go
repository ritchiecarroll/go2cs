package a

type T struct{}

func (T) Foo() {}

func Iface() any    { return struct{ V interface{ Foo() } }{T{}} }
func IfaceNil() any { return struct{ V interface{ Foo() } }{} }
func Ptr() any {
	return struct {
		P *struct{ N int }
		X int
	}{X: 3}
}
func Full() any {
	return struct {
		P *struct{ N int }
		X int
	}{&struct{ N int }{1}, 3}
}
func Low() any { return struct{ P *struct{ n int } }{} }

func IsIface(x any) bool {
	v, ok := x.(struct{ V interface{ Foo() } })
	if ok && v.V != nil {
		v.V.Foo()
	}
	return ok
}
func IsPtr(x any) bool {
	v, ok := x.(struct {
		P *struct{ N int }
		X int
	})
	return ok && v.X == 3
}
func IsLow(x any) bool { _, ok := x.(struct{ P *struct{ n int } }); return ok }
