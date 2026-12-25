package main

import "fmt"

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }
func (s small) Extra() int     { return int(s) * 2 }
func (s small) More() int      { return 1 }

type Namer interface{ String() string }

type namer interface{ String() string }

type big interface {
	String() string
	Extra() int
}

type twin interface {
	String() string
	Extra() int
}

type late interface {
	String() string
	Extra() int
}

type wider interface {
	String() string
	Extra() int
	More() int
}

type embBig interface {
	big
	More() int
}

func main() { calls() }
