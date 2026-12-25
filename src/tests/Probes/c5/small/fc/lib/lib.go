package lib

type I interface{ Decode() string }
type decI interface{ Decode() string }
type Inner struct{ decI }
type A interface{ seal() string }

func Wrap(d I) Inner { return Inner{d} }
