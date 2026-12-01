package main

import "fmt"

// A constraint with a type term AND a method: the converter lifts it to a generic interface, and the
// type that satisfies it is recorded for go2cs-gen to implement.
type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

type Stringer interface {
	~string
	String() string
}

func show[T Stringer](t T) string { return t.String() + "/" + string(t) }

func main() {
	fmt.Println(show(Mode("on")))
}
