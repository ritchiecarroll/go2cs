package lib

type Pair interface {
	First() string
	Second() string
}

type Impl struct{ N string }

func (i Impl) First() string  { return i.N + " first" }
func (i Impl) Second() string { return i.N + " second" }
