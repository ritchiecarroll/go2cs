package main

import "fmt"

func oldThenWrite[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		v[0] = 9
		return old, v
	}
	var zero T
	return zero, zero
}

func oldWritten[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		old[0] = 9
		return old, v
	}
	var zero T
	return zero, zero
}

func oldThenPtrWrite[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		p := &v
		(*p)[0] = 9
		return old, v
	}
	var zero T
	return zero, zero
}

func oldThenCall[T ~[2]int](x any, set func(*T)) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		set(&v)
		return old, v
	}
	var zero T
	return zero, zero
}

func oldThenClosure[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		func() { v[0] = 9 }()
		return old, v
	}
	var zero T
	return zero, zero
}

func oldThenSlice[T ~[2]int](x any) (T, T) {
	switch v := x.(type) {
	case T:
		old := v
		copy(v[:], []int{9})
		return old, v
	}
	var zero T
	return zero, zero
}

func stored[T ~[2]int](x any, keep *[]T) T {
	switch v := x.(type) {
	case T:
		*keep = append(*keep, v)
		v[0] = 9
		return v
	}
	var zero T
	return zero
}

func plainLocal[T ~[2]int](a T, set func(*T)) (T, T) {
	b := a
	old := b
	set(&b)
	return old, b
}

func main() {
	var x any = [2]int{1, 2}
	set := func(p *[2]int) { p[0] = 9 }
	fmt.Println(oldThenWrite[[2]int](x))
	fmt.Println(oldWritten[[2]int](x))
	fmt.Println(oldThenPtrWrite[[2]int](x))
	fmt.Println(oldThenCall(x, set))
	fmt.Println(oldThenClosure[[2]int](x))
	fmt.Println(oldThenSlice[[2]int](x))
	var keep [][2]int
	fmt.Println(stored(x, &keep), keep)
	fmt.Println(plainLocal([2]int{1, 2}, set))
	fmt.Println(x)
}
