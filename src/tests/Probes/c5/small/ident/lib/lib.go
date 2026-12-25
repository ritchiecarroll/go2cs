package lib

type A interface{ seal() string }
type v struct{}

func (v) seal() string { return "lib" }
func New() A           { return v{} }
func Call(a A) string  { return a.seal() }
