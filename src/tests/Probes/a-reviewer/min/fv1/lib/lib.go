package lib

type Stringer interface{ String() string }

type ID int

func (i ID) String() string { return "id" }

func Show[T Stringer](v T) string { return "<" + v.String() + ">" }

func Apply[T any](v T, f func(T) string) string { return f(v) }
