package lib2

type decI interface{ Decode() string }
type Inner struct{ decI }
type impl struct{}

func (impl) Decode() string { return "dec" }
func New() Inner            { return Inner{impl{}} }
