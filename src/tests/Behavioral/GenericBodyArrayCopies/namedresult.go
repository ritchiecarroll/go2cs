package main

import "fmt"

// A copy of a named result: a bare return, or a recovered panic, hands the result to the caller, so what is written to the
// copy afterwards does not reach it.

func resultElem[P triple](x P) (res P, first int) {
	res = x
	v := res
	v[0] = 9
	first = v[0]
	return
}

func resultWhole[P triple](x, y P) (res P) {
	res = x
	v := res
	v = y
	_ = v
	return
}

func resultRecovered[P triple](x P) (res P) {
	defer func() { recover() }()
	res = x
	v := res
	v[0] = 9
	panic(v[0])
}

func resultBoxed[P triple](x, y P) (res P, box any) {
	res = x
	box = res
	if x[0] > 0 {
		res[1] = 8
	}
	return
}

func resultReturned[P triple](x P) (res P) {
	res = x
	v := res
	v[0] = 9
	return v
}

func resultLiteral[P triple](x P) P {
	return func() (res P) {
		res = x
		v := res
		v[0] = 9
		return
	}()
}

func resultStruct[E any](x bunch[E], e E) (res bunch[E]) {
	res = x
	v := res
	v.a[0] = e
	return
}

func resultHolder[P triple](x tray[P]) (res tray[P]) {
	res = x
	v := res
	v.v[0] = 9
	return
}

func resultSwap[P triple](x P, mk func() P) (res P) {
	res = x
	o := mk()
	o, res = res, o
	return
}

func namedResults() {
	fmt.Println(resultElem([3]int{1, 2, 3}))
	fmt.Println(resultElem(trio{1, 2, 3}))
	fmt.Println(resultWhole(trio{1}, trio{2}), resultWhole([3]int{1}, [3]int{2}))
	fmt.Println(resultRecovered(trio{1, 2, 3}))
	fmt.Println(resultBoxed(trio{1, 2, 3}, trio{4}))
	fmt.Println(resultReturned(trio{1, 2, 3}))
	fmt.Println(resultLiteral(trio{1, 2, 3}))
	fmt.Println(resultStruct(bunch[string]{a: [3]string{"a", "b"}}, "z"))
	fmt.Println(resultHolder(tray[trio]{v: trio{1, 2, 3}, n: 4}))
	fmt.Println(resultSwap(trio{1, 2, 3}, func() trio { return trio{5} }))
}
