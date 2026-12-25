package main

import (
	"sameadapt/lib"
	"sameadapt/typed"
)

// A local struct with the same name as the foreign one, whose method takes other parameters.
type SinkImpl struct{ Base int }

func (e *SinkImpl) Create(tag string, n int) int { return e.Base + n + len(tag) }

func main() {
	var s lib.Sink = &typed.SinkImpl{Base: 40}
	println(lib.Use(s))
	l := &SinkImpl{Base: 1}
	println(l.Create("ab", 2))
}
