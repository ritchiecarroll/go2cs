package parts

type Base struct{ N string }

func (b Base) Name() string     { return "base " + b.N }
func (b *Base) Rename(n string) { b.N = n }
func (b Base) Size() int        { return len(b.N) }

type Named interface {
	Name() string
	Size() int
}
