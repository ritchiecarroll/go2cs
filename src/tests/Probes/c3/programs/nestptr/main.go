package main

import "fmt"

func mk[T any](v T) any     { return &struct{ In struct{ Y T } }{struct{ Y T }{v}} }
func ask[E any](a any) bool { _, ok := a.(*struct{ In struct{ Y E } }); return ok }

func mkKeyed[T any](v T) any     { return &struct{ K struct{ Y T } }{K: struct{ Y T }{Y: v}} }
func askKeyed[E any](a any) bool { _, ok := a.(*struct{ K struct{ Y E } }); return ok }

func mkSlice[T any](v T) any     { return &struct{ S []struct{ Y T } }{[]struct{ Y T }{{v}, {Y: v}}} }
func askSlice[E any](a any) bool { _, ok := a.(*struct{ S []struct{ Y E } }); return ok }

func mkMap[T any](v T) any {
	return &struct{ M map[string]struct{ Y T } }{map[string]struct{ Y T }{"a": {v}}}
}
func askMap[E any](a any) bool { _, ok := a.(*struct{ M map[string]struct{ Y E } }); return ok }

func mkPtr[T any](v T) any     { return &struct{ P *struct{ Y T } }{&struct{ Y T }{v}} }
func askPtr[E any](a any) bool { _, ok := a.(*struct{ P *struct{ Y E } }); return ok }

func mkVar[T any](v T) any {
	in := struct{ Z T }{v}
	out := &struct{ V struct{ Z T } }{in}
	out.V = struct{ Z T }{v}
	return out
}
func askVar[E any](a any) bool { _, ok := a.(*struct{ V struct{ Z E } }); return ok }

func mkPlain[T any](v T) any {
	return &struct {
		N struct{ C int }
		X T
	}{struct{ C int }{1}, v}
}
func askPlain[E any](a any) bool {
	_, ok := a.(*struct {
		N struct{ C int }
		X E
	})
	return ok
}

func mkFunc[T any](v T) any {
	return &struct{ F func(struct{ Y T }) T }{func(a struct{ Y T }) T { return a.Y }}
}
func askFunc[E any](a any) bool { _, ok := a.(*struct{ F func(struct{ Y E }) E }); return ok }

func main() {
	fmt.Println("in", ask[int](mk(1)), ask[string](mk(1)))
	fmt.Println("keyed", askKeyed[int](mkKeyed(1)), askKeyed[string](mkKeyed(1)))
	fmt.Println("slice", askSlice[int](mkSlice(1)), askSlice[string](mkSlice(1)))
	fmt.Println("map", askMap[int](mkMap(1)), askMap[string](mkMap(1)))
	fmt.Println("ptr", askPtr[int](mkPtr(1)), askPtr[string](mkPtr(1)))
	fmt.Println("var", askVar[int](mkVar(1)), askVar[string](mkVar(1)))
	fmt.Println("plain", askPlain[int](mkPlain(1)), askPlain[string](mkPlain(1)))
	fmt.Println("func", askFunc[int](mkFunc(1)), askFunc[string](mkFunc(1)))
}
