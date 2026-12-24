package main

type Wan struct {
	In struct {
		M mile
		n int
	}
	As []struct {
		M mile
		n int
	}
}

func (w Wan) Get() struct {
	M mile
	n int
} {
	return w.In
}

func (w *Wan) Ptr() *struct {
	M mile
	n int
} {
	return &w.In
}

func Measure(i interface {
	Len() mile
	name() string
}) string {
	return i.name()
}

func Opts(m map[string]struct{ On bool }) bool { return m["a"].On }

var Pair = struct{ A, B int }{3, 4}

func Shut(c interface{ Close() struct{ Err string } }) string { return c.Close().Err }

func Do(f func(struct{ A, B int }) int) int { return f(Pair) }

type Gen[T any] struct{ Rows []struct{ K T } }

type hidden struct{ in struct{ K int } }

type Alias = struct{ Z int }

func Spell(v struct {
	B byte
	A any
}) (byte, any) {
	return v.B, v.A
}
