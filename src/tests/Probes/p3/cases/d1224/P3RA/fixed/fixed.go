package fixed

import "fmt"

type Enc struct{ Count int }

func (e *Enc) Encode(s string) string { e.Count++; return "fixed ptr " + s }

type Plain struct{ Name string }

func (p Plain) Encode(s string) string { return "fixed " + p.Name + " " + s }

type Func func(string) string

func (f Func) Encode(s string) string { return f(s) }

type Level int

func (l Level) Encode(s string) string { return fmt.Sprint("fixed level ", int(l), " ", s) }

type Box[T any] struct{ V T }

func (b Box[T]) Encode(s string) string { return fmt.Sprint("fixed box ", b.V, " ", s) }

type Coder interface{ Encode(string) string }

type List []string

func (l List) Encode(s string) string { return fmt.Sprint("fixed list ", len(l), " ", s) }

func Wrap(c Coder) Coder { return c }

var Default Coder = Level(4)
