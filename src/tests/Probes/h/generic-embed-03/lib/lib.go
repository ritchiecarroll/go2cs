package lib

import "example.com/janbcall/models"

type HasID interface{ ID() string }

type Model[T HasID] struct{ get func() []T }

func (m *Model[T]) GetItems() []T { return m.get() }
func (m *Model[T]) First() string { return m.get()[0].ID() }

type View[T HasID] struct{ *Model[T] }

type Branches struct{ *View[*models.Item] }

type Tree struct{ Branches *Branches }

func New() *Tree {
	items := []*models.Item{{"a"}, {"b"}}
	return &Tree{&Branches{&View[*models.Item]{&Model[*models.Item]{func() []*models.Item { return items }}}}}
}
