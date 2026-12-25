package embedded

type Unimplemented struct{}

func (*Unimplemented) Start(name string) string { return "unimplemented " + name }
func (*Unimplemented) End() error               { return nil }
