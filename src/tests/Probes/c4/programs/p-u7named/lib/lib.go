package lib

type writer interface{ Write() string }
type Write struct{ writer }
type impl struct{}

func (impl) Write() string { return "w" }
func New() Write           { return Write{impl{}} }
