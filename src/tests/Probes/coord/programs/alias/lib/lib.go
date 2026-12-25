package lib

type Tri interface {
	A() string
	B() string
	C() string
}

type Impl struct{ S string }

func (i Impl) A() string { return i.S + ".A" }
func (i Impl) B() string { return i.S + ".B" }
func (i Impl) C() string { return i.S + ".C" }
