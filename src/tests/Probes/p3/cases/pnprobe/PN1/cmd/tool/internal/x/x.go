package x

func Double(n int) int { return n * 2 }

type Acc struct{ N int }

func (a *Acc) Add(d int) { a.N += d }
