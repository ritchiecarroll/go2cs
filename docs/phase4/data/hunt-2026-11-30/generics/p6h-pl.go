package main

import "fmt"

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type Stringer interface {
	~string
	String() string
}

func show[T Stringer](t T) string {
	var s fmt.Stringer = t
	return s.String()
}

func conv[T Stringer](t T) fmt.Stringer { return t }

func inline[T interface {
	~string
	String() string
}](t T) fmt.Stringer {
	return fmt.Stringer(t)
}

func main() {
	fmt.Println(show(Mode("a")), conv(Mode("b")), inline(Mode("c")))
}
