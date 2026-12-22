package main

import (
	"fmt"

	"WitnessTupleInterfaceSlot/lib"
)

type pod struct{ name string }

func (p *pod) Kind() string {
	if p == nil {
		return "pod(nil)"
	}
	return "pod:" + p.name
}

func (p *pod) Reach() string { return "reach:" + p.Kind() }

func main() {
	good := lib.Source[*pod]{List: func() (*pod, error) { return &pod{"a"}, nil }}
	fmt.Println(lib.Check(good))

	o, err := lib.Get(good)
	fmt.Println(o.Kind(), err)

	// A nil *pod converts to a NON-nil interface holding a nil pointer, as Go's does.
	typedNil := lib.Source[*pod]{List: func() (*pod, error) { return nil, nil }}
	fmt.Println(lib.Check(typedNil))

	failing := lib.Source[*pod]{List: func() (*pod, error) { return nil, lib.ErrGone }}
	fmt.Println(lib.Failing(failing))

	fmt.Println(lib.Define(good))
	fmt.Println(lib.Poll(good))

	reach := func() (*pod, error) { return &pod{"r"}, nil }
	fmt.Println(lib.ReachAssign(reach))
	fmt.Println(lib.ReachDefine(reach))
	r, err := lib.ReachReturn(reach)
	fmt.Println(r.Reach(), err)
	var none *pod
	fmt.Println(lib.ReachVar(func() (lib.Reacher, lib.Reacher) { return &pod{"x"}, none }))
	fmt.Println(lib.ReachVar(func() (*pod, *pod) { return &pod{"y"}, none }))
	fmt.Println(lib.ReachArg(reach))
	fmt.Println(lib.ReachKept(reach, &pod{"k"}))
}
