package lib

import "example.com/thirdany/models"

type HasID interface{ ID() string }

type Model[T any] struct{ get func() []T }

func (m *Model[T]) GetItems() []T { return m.get() }

type Branches struct{ *Model[*models.Item] }

type Tree struct{ Branches *Branches }

func New() *Tree {
	items := []*models.Item{{"a"}, {"b"}}
	return &Tree{&Branches{&Model[*models.Item]{func() []*models.Item { return items }}}}
}
