package main

import (
	"fmt"
	"time"
)

type named interface {
	~int
	fmt.Stringer
}

func names[T named](vs ...T) (s string) {
	for _, v := range vs {
		s += v.String() + " "
	}
	return s
}

func main() {
	fmt.Println(names(time.March, time.May))
	fmt.Println(names(time.Monday))
}
