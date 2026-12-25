package p

type Doer interface{ do(int) }

type Base int

func (Base) do(int) {}
