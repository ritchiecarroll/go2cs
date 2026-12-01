package main

import (
	"errors"
	"fmt"
)

type Svc struct{ name string }

func (s *Svc) Do(fail bool) (res string, err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok && errors.Is(e, errFatal) {
				panic(fmt.Sprintf("%s: re-panic %v", s.name, e))
			}
			err = fmt.Errorf("%s recovered: %v", s.name, r)
			res = "partial"
		}
	}()
	res = "ok"
	if fail {
		panic("soft")
	}
	return res, nil
}

var errFatal = errors.New("fatal")

func (s Svc) Hard() (n int) {
	defer func() {
		r := recover()
		fmt.Println("Hard recovered", r, n)
		n = -1
		panic(fmt.Sprint("again:", r))
	}()
	n = 5
	panic(errFatal)
}

func main() {
	s := &Svc{"svc"}
	fmt.Println(s.Do(false))
	fmt.Println(s.Do(true))
	func() {
		defer func() { fmt.Println("outer recovered:", recover()) }()
		fmt.Println(Svc{"v"}.Hard())
	}()
	func() {
		defer func() {
			r := recover()
			fmt.Printf("%T %v\n", r, r)
		}()
		var m map[string]int
		m["x"] = 1
	}()
	func() {
		defer func() {
			r := recover()
			err, ok := r.(error)
			fmt.Println(ok, err)
		}()
		var a []int
		_ = a[3]
	}()
}
