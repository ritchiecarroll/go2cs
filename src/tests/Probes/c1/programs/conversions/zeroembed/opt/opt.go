package opt

type Settings struct{ N int }

type EmbeddableAdapter struct{}

func (*EmbeddableAdapter) Apply(_ *Settings) {}
