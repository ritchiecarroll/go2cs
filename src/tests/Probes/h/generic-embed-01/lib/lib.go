package lib

type HasID interface{ ID() string }

type Item struct{ Name string }

func (i *Item) ID() string { return i.Name }

type Model[T HasID] struct{ get func() []T }

func (m *Model[T]) GetItems() []T { return m.get() }

type Branches struct{ *Model[*Item] }

type Tree struct{ Branches *Branches }

func New() *Tree {
	items := []*Item{{"a"}, {"b"}}
	return &Tree{&Branches{&Model[*Item]{func() []*Item { return items }}}}
}
