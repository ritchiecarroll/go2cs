package lib

type In struct{ A [2]int; b [2]string }
type Mid struct{ In; N int }
type Gen[T any] struct{ V [2]T }

func ExpRec() any            { return recover() }
func expRec() any            { return recover() }
func Defers()                { defer expRec(); panic("lib") }
var FV = expRec
func Write(xs ...int)        { xs[0] = 99 }
func Keep(xs ...int) []int   { return xs }
func App(xs ...int) []int    { return append(xs[:1], 55) }
func Str(m *Mid) *Mid        { c := *m; c.A[0] = 50; c.b[1] = "z"; return &c }
func B(m Mid) string         { return m.b[1] }

type W struct{ xs []int }

func (w *W) Add(xs ...int) { w.xs = append(xs[:0], xs...); w.xs[0] = -1 }

type I interface{ Do(xs ...int) }

func (w *W) Do(xs ...int) { xs[1] = -2 }
