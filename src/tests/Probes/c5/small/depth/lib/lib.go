package lib

type A interface{ Name() string }
type M struct{ A }
type N string

func (n N) Name() string { return string(n) }
