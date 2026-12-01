package main

import (
	"errors"
	"fmt"
)

func Try[T any](f func() T) (r T, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("recovered: %v", e)
		}
	}()
	return f(), nil
}

func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	v, err := Try(func() int { return 7 })
	fmt.Println(v, err)
	s, err := Try(func() string { var m map[string]int; m["x"] = 1; return "no" })
	fmt.Printf("%q %v\n", s, err)
	a, err := Try(func() []int { var xs []int; return xs[:3] })
	fmt.Println(a == nil, err)
	n, err := Try(func() int { return Must(0, errors.New("boom")) })
	fmt.Println(n, err)
}
