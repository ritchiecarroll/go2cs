package lib

type Namer interface{ Name() string }

func Show[T Namer](t T) string { return "<" + t.Name() + ">" }
