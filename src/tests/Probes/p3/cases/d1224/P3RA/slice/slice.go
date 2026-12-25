package slice

import "fmt"

type Enc struct{ Count int }

func (e *Enc) Encode(s string) string { e.Count++; return "slice ptr " + s }

type Plain struct{ Name string }

func (p Plain) Encode(s string) string { return "slice " + p.Name + " " + s }

type Func func(string) string

func (f Func) Encode(s string) string { return f(s) }

type Level int

func (l Level) Encode(s string) string { return fmt.Sprint("slice level ", int(l), " ", s) }

type Box[T any] struct{ V T }

func (b Box[T]) Encode(s string) string { return fmt.Sprint("slice box ", b.V, " ", s) }

type Coder interface{ Encode(string) string }

type List []string

func (l List) Encode(s string) string { return fmt.Sprint("slice list ", len(l), " ", s) }

func Wrap(c Coder) Coder { return c }

var Default Coder = Level(9)
