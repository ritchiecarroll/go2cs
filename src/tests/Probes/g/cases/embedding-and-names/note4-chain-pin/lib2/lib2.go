package lib2

type decI interface{ Decode() string }

type dec2 string

func (d dec2) Decode() string { return "chained " + string(d) }

type Inner struct{ decI }

func NewInner(s string) Inner { return Inner{dec2(s)} }
