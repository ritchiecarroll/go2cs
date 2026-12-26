package main

import (
	"fmt"
	"testing"
)

type mine interface {
	testing.TB
	Name() string
}

func helped(t testing.TB) bool { return t.Failed() }

func ask(v any) {
	_, a := v.(testing.TB)
	_, b := v.(mine)
	_, c := v.(interface {
		Helper()
		Errorf(string, ...any)
	})
	fmt.Printf("%T %v %v %v\n", v, a, b, c)
}

func main() {
	fmt.Println(helped(&testing.T{}))
	ask(&testing.T{})
	ask(&testing.B{})
}
