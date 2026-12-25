package lib

type HasID interface{ ID() string }

type Item struct{ Name string }

func (i *Item) ID() string { return i.Name }

type Model[T HasID] struct{ get func() []T }

func (m *Model[T]) GetItems() []T { return m.get() }
func (m *Model[T]) Len() int      { return len(m.get()) }

type View[T HasID] struct {
	*Model[T]
	filter string
}

func (v *View[T]) Filter() string { return v.filter }

type Trait struct{ n int }

func (t *Trait) Focus() int { return t.n }

type Branches struct {
	*View[*Item]
	*Trait
}

type Tree struct{ Branches *Branches }

func New() *Tree {
	items := []*Item{{"a"}, {"b"}}
	return &Tree{&Branches{&View[*Item]{&Model[*Item]{func() []*Item { return items }}, "f"}, &Trait{7}}}
}
