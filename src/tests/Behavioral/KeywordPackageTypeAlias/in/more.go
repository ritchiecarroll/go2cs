package in

import "fmt"

type Any interface{}

type Fn = func(int) int

type M = map[string]A

type E struct{ N int }

func (e E) Kind() string { return "e" }

type Kind int

type Err = *E

type I = interface{ Kind() string }

func (k Kind) String() string { return fmt.Sprint("k", int(k)) }

const Lo Kind = 1
