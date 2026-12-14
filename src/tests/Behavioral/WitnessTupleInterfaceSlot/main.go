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
}
