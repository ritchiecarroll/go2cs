package main

import "fmt"

type X struct{ n int }

func (x X) String() string { return fmt.Sprint(x.n) }

func ret(x X) string { return interface{ String() string }(x).String() }

func local(x X) string {
	s := interface{ String() string }(x).String()
	return s
}

func value(x X) fmt.Stringer { return interface{ String() string }(x) }

func main() {
	fmt.Println(ret(X{1}), local(X{2}), value(X{3}))
}
