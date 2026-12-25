package lib

import (
	"fmt"
	"unsafe"
)

// Size reads the memory of its value; Name only calls its method; Report hands its value to both.
func Size[S fmt.Stringer](s S) string { return fmt.Sprint(s.String(), ":", unsafe.Sizeof(s)) }

func Name[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Report[S fmt.Stringer](s S) string { return Size(s) + " " + Name(s) }

type Level int8

func (l Level) String() string { return fmt.Sprint("level", int(l)) }

func Levels() string { return Report(Level(3)) + " " + Name(Level(4)) }
