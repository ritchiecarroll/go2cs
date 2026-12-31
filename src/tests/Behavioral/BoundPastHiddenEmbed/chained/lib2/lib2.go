package lib2

type decI interface{ Decode() string }
type dec struct{ s string }

func (d dec) Decode() string { return "dec " + d.s }

type Inner struct{ decI }

func NewInner(s string) Inner { return Inner{dec{s}} }

type deep struct{ n int }

func (d *deep) Up() int { d.n++; return d.n }
func (d deep) At() int  { return d.n }

type Deep struct{ deep }
type PDeep struct{ *deep }

func NewPDeep(n int) PDeep { return PDeep{&deep{n}} }
