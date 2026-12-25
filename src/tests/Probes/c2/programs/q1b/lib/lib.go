package lib

import "fmt"

type Ctx struct{ N int }

var Reg = map[string]interface {
	fmt.Stringer
	Provision(Ctx) error
}{}

var Ch = make(chan interface{ Provision(Ctx) error }, 2)

var List = []interface{ String() string }{}

func Add(name string, v interface {
	fmt.Stringer
	Provision(Ctx) error
}) {
	Reg[name] = v
	List = append(List, v)
	Ch <- v
}
