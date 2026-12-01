package main

import "fmt"

type arr [2]int

func (a arr) First(n int) int { return a[0] + n }

type firster interface{ First(n int) int }

func pick[T any](x T, n int) T { return x }

func pick2[T any](n int, x T) T { return x }

func use[T any](x T) string { return fmt.Sprint(x) }

func earlierArg[T any](x T, mut func() int) T { return pick2(mut(), x) }

func recvLater[T firster](x T, mut func() int) int { return x.First(mut()) }

func nested[T any](x T, mut func() int) T { return pick(pick(x, 1), mut()) }

func loopUse[T any](x T, mut func() int) string {
	s := ""
	for i := 0; i < 2; i++ {
		s += use(x)
		mut()
	}
	return s
}

func closureRead[T any](x T, mut func() int) T {
	f := func() T { return x }
	mut()
	return f()
}

func deferRead[T any](x T, out *T, mut func() int) {
	defer func() { *out = x }()
	mut()
}

func ifHeader[T any](x T, mut func() int) string {
	if v := pick(x, mut()); true {
		return use(v)
	}
	return ""
}

func switchCase[T any](x T, mut func() int) string {
	y := x
	switch {
	case mut() == 0:
		return use(y)
	}
	return use(y)
}

func rangeArr[A ~[2]int](x A, mut func() int) int {
	s := 0
	for _, e := range x {
		mut()
		s += e
	}
	return s
}

func rangeIdx[A ~[2]int](x A, mut func() int) int {
	s := 0
	for i := range x {
		mut()
		s += x[i]
	}
	return s
}

func forInit[T any](x T, mut func() int) string {
	s := ""
	for y := x; len(s) < 12; mut() {
		s += use(y)
	}
	return s
}

func afterCall[T any](x T, mut func() int) string {
	a := use(x)
	mut()
	return a
}

func twoReads[T any](x T, mut func() int) string {
	a := use(x)
	mut()
	return a + use(x)
}

func main() {
	var src arr
	reset := func() { src = arr{1, 2} }
	mut := func() int { src[0] = 9; return 0 }
	reset()
	fmt.Println(earlierArg(src, mut))
	reset()
	fmt.Println(recvLater(src, mut))
	reset()
	fmt.Println(nested(src, mut))
	reset()
	fmt.Println(loopUse(src, mut))
	reset()
	fmt.Println(closureRead(src, mut))
	reset()
	var out arr
	deferRead(src, &out, mut)
	fmt.Println(out)
	reset()
	fmt.Println(ifHeader(src, mut))
	reset()
	fmt.Println(switchCase(src, mut))
	reset()
	fmt.Println(rangeArr(src, mut))
	reset()
	fmt.Println(rangeIdx(src, mut))
	reset()
	fmt.Println(forInit(src, mut))
	reset()
	fmt.Println(afterCall(src, mut))
	reset()
	fmt.Println(twoReads(src, mut))
}
