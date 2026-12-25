package lib2

type decI interface{ Decode() string }
type Inner struct{ decI }
type imp struct{}

func (imp) Decode() string { return "imp" }
func New() Inner { return Inner{imp{}} }
