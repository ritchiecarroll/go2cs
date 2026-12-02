package main

import "fmt"

func addrThenAssign[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		p := &v
		var z T
		z[0] = 7
		*p = z
		return v, *p
	}
	var zero T
	return zero, zero
}

func viaAnyConv[T ~[2]int](a T) (T, T) {
	var r T
	switch v := any(a).(type) {
	case T:
		v[0] = 9
		r = v
	}
	return r, a
}

func inClosureWrite[T ~[2]int](x any) T {
	switch v := x.(type) {
	case T:
		func() { v[1] = 5 }()
		return v
	}
	var zero T
	return zero
}

type holder[T ~[2]int] struct{ x any }

func (h holder[T]) get() T {
	switch v := h.x.(type) {
	case T:
		v[0] = 3
		return v
	}
	var zero T
	return zero
}

type pair struct {
	n int
	a [2]int
}

func structCase[T any](x any, set func(*T)) T {
	switch v := x.(type) {
	case T:
		set(&v)
		return v
	}
	var zero T
	return zero
}

func readOnly[T ~[2]int](x any) int {
	switch v := x.(type) {
	case T:
		return v[0] + v[1]
	}
	return -1
}

func nestedSwitch[T ~[2]int](x any) T {
	switch v := x.(type) {
	case T:
		switch w := any(v).(type) {
		case T:
			w[0] = 6
			v[1] = 6
			return w
		}
	}
	var zero T
	return zero
}

func main() {
	var x any = [2]int{1, 2}
	a, b := addrThenAssign[[2]int](x)
	fmt.Println("address then assign:", a, b, x)
	c, d := viaAnyConv([2]int{1, 2})
	fmt.Println("any conversion:", c, d)
	fmt.Println("closure write:", inClosureWrite[[2]int](x), x)
	fmt.Println("method:", holder[[2]int]{x: x}.get(), x)
	var y any = pair{1, [2]int{1, 2}}
	fmt.Println("struct:", structCase(y, func(p *pair) { p.n = 4; p.a[0] = 4 }), y)
	fmt.Println("read only:", readOnly[[2]int](x), x)
	fmt.Println("nested:", nestedSwitch[[2]int](x), x)
}
