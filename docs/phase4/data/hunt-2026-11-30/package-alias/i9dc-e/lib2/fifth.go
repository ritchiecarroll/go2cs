package lib2

type Flags uint64

func (b Flags) Via(k A1, j A2) (A1, A2) { return k + A1(b), j + A2(b) }
