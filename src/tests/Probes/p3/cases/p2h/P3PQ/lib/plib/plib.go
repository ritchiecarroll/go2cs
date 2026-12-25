package plib

import "fmt"

type Namer interface{ String() string }

type Big interface {
	String() string
	Extra() int
}

type Wide interface {
	Big
	More() int
}

func Show(s fmt.Stringer) string { return "show:" + s.String() }
