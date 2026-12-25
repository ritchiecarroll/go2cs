package lib_x

type Conn interface{ B() string }
type V struct{}

func (V) B() string { return "b" }
