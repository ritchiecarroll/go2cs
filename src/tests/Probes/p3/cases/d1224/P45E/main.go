// The unnamed struct inside the asserted struct, in the other places it can stand, made in another function.
package main

import "fmt"

func mkKeyed[T any](v T) any { return &struct{ In struct{ Y T } }{In: struct{ Y T }{Y: v}} }
func mkSlice[T any](v T) any { return &struct{ L []struct{ Y T } }{[]struct{ Y T }{{v}, {Y: v}}} }
func mkMap[T any](v T) any {
	return &struct{ M map[string]struct{ Y T } }{map[string]struct{ Y T }{"k": {v}}}
}
func mkPtr[T any](v T) any  { return &struct{ P *struct{ Y T } }{&struct{ Y T }{v}} }
func mkLate[T any](v T) any {
	p := &struct{ In struct{ Y T } }{}
	p.In = struct{ Y T }{v}
	return p
}
func mkVar[T any](v T) any {
	in := struct{ Y T }{v}
	return &struct{ In struct{ Y T } }{in}
}

func askIn[E any](a any) (E, bool) {
	if p, ok := a.(*struct{ In struct{ Y E } }); ok {
		return p.In.Y, true
	}
	var z E
	return z, false
}
func askSlice[E any](a any) int {
	if p, ok := a.(*struct{ L []struct{ Y E } }); ok {
		p.L = append(p.L, struct{ Y E }{})
		return len(p.L)
	}
	return -1
}
func askMap[E any](a any) (E, bool) {
	if p, ok := a.(*struct{ M map[string]struct{ Y E } }); ok {
		return p.M["k"].Y, true
	}
	var z E
	return z, false
}
func askPtr[E any](a any) (E, bool) {
	if p, ok := a.(*struct{ P *struct{ Y E } }); ok {
		return p.P.Y, true
	}
	var z E
	return z, false
}

func main() {
	fmt.Println(1, fmt.Sprint(askIn[int](mkKeyed(1))), fmt.Sprint(askIn[string](mkKeyed(1))), fmt.Sprint(askIn[int](mkLate(2))), fmt.Sprint(askIn[int](mkVar(3))))
	fmt.Println(2, askSlice[int](mkSlice(1)), askSlice[string](mkSlice(1)), fmt.Sprint(askMap[int](mkMap(4))), fmt.Sprint(askPtr[int](mkPtr(5))), fmt.Sprint(askPtr[string](mkPtr(5))))
}
