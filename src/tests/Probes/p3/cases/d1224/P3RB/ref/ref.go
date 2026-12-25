package ref

import "fmt"

type Enc struct{ Count int }

func (e *Enc) Encode(s string) string { e.Count++; return "ref ptr " + s }

type Plain struct{ Name string }

func (p Plain) Encode(s string) string { return "ref " + p.Name + " " + s }

type Func func(string) string

func (f Func) Encode(s string) string { return f(s) }

type Level int

func (l Level) Encode(s string) string { return fmt.Sprint("ref level ", int(l), " ", s) }

type Box[T any] struct{ V T }

func (b Box[T]) Encode(s string) string { return fmt.Sprint("ref box ", b.V, " ", s) }

type Coder interface{ Encode(string) string }

type List []string

func (l List) Encode(s string) string { return fmt.Sprint("ref list ", len(l), " ", s) }

func Wrap(c Coder) Coder { return c }

var Default Coder = Level(5)
