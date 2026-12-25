package inner

type DialSettings struct{ Name string }
type EmbeddableAdapter struct{}

func (*EmbeddableAdapter) Apply(_ *DialSettings) {}
