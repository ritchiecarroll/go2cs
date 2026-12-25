package x

type Conn interface{ A() string }
type V struct{}

func (V) A() string { return "a" }
