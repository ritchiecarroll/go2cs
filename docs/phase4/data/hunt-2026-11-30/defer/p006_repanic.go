package main

import (
	"errors"
	"fmt"
	"runtime"
)

func repanic() (err error) {
	defer func() {
		r := recover()
		err = fmt.Errorf("outer got %v", r)
	}()
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprint("re:", r))
		}
	}()
	panic("first")
}

func panicInDefer() (msg string) {
	defer func() {
		msg = fmt.Sprint("final:", recover())
	}()
	defer func() {
		panic("second")
	}()
	panic("first")
}

func indexErr() (err error) {
	defer func() {
		r := recover()
		if re, ok := r.(runtime.Error); ok {
			err = re
		}
	}()
	s := []int{1, 2}
	i := 5
	_ = s[i]
	return nil
}

func divZero() (res string) {
	defer func() {
		if r := recover(); r != nil {
			res = fmt.Sprint("div:", r)
		}
	}()
	a, b := 1, 0
	return fmt.Sprint(a / b)
}

func nilMap() (res string) {
	defer func() { res = fmt.Sprint("nilmap:", recover()) }()
	var m map[string]int
	m["x"] = 1
	return "no"
}

func panicNil() (res string) {
	defer func() {
		r := recover()
		var pe *runtime.PanicNilError
		res = fmt.Sprint("nil-panic:", errors.As(r.(error), &pe), r)
	}()
	panic(nil)
}

func customErr() (res string) {
	defer func() {
		r := recover()
		if e, ok := r.(error); ok && errors.Is(e, errSentinel) {
			res = "sentinel matched"
			return
		}
		res = "no match"
	}()
	panic(fmt.Errorf("wrap: %w", errSentinel))
}

var errSentinel = errors.New("sentinel")

func recoverReturnsNilAfter() (a, b any) {
	defer func() {
		a = recover()
		b = recover()
	}()
	panic(42)
}

func main() {
	fmt.Println(repanic())
	fmt.Println(panicInDefer())
	fmt.Println(indexErr())
	fmt.Println(divZero())
	fmt.Println(nilMap())
	fmt.Println(panicNil())
	fmt.Println(customErr())
	fmt.Println(recoverReturnsNilAfter())
}
