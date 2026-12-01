package main

import "fmt"

type Level int

const (
	Debug Level = iota
	Info
	Warn
)

func (l Level) String() string {
	switch l {
	case Debug:
		return "DEBUG"
	case Info:
		return "INFO"
	}
	return fmt.Sprintf("Level(%d)", int(l))
}

func Names[E fmt.Stringer](es ...E) []string {
	var r []string
	for _, e := range es {
		r = append(r, e.String())
	}
	return r
}

func Max[E ~int](es ...E) E {
	m := es[0]
	for _, e := range es {
		if e > m {
			m = e
		}
	}
	return m
}

func main() {
	fmt.Println(Names(Debug, Warn, Info), Max(Debug, Warn, Info), Max(Info, 7))
	fmt.Printf("%v %d %s\n", Max(Warn), Max(Warn), Max(Info))
}
