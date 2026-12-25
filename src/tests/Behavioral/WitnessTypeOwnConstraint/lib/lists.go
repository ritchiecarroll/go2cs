package lib

import (
	"strings"

	"WitnessTypeOwnConstraint/models"
)

// HasID is the constraint of the lists below. Each list calls it, so each takes a witness beside its element type.
type HasID interface{ ID() string }

type FilteredList[T HasID] struct {
	All    []T
	Filter string
}

func (l *FilteredList[T]) IsFiltering() bool { return l.Filter != "" }

func (l *FilteredList[T]) Items() []T {
	var kept []T
	for _, item := range l.All {
		if strings.Contains(item.ID(), l.Filter) {
			kept = append(kept, item)
		}
	}
	return kept
}

type Cursor[T HasID] struct {
	list *FilteredList[T]
	At   int
}

func (c *Cursor[T]) Selected() (T, int) { return c.list.Items()[c.At], c.At }

func (c *Cursor[T]) SelectedID() string {
	item, _ := c.Selected()
	return item.ID()
}

func (c *Cursor[T]) Find(want func(T) bool) (index int, found bool) {
	for i, item := range c.list.Items() {
		if want(item) {
			return i, true
		}
	}
	return -1, false
}

type View[T HasID] struct {
	*FilteredList[T]
	*Cursor[T]
}

func NewView[T HasID](items ...T) *View[T] {
	list := &FilteredList[T]{All: items}
	return &View[T]{list, &Cursor[T]{list: list}}
}

// Branches and Tags are no generic types, and the methods they promote are exported: another package calls them.
type Branches struct{ *View[*models.Branch] }

type Tags struct{ *View[models.Tag] }

func NewBranches(names ...string) *Branches {
	var all []*models.Branch
	for _, name := range names {
		all = append(all, &models.Branch{Name: name})
	}
	return &Branches{NewView(all...)}
}

func NewTags(names ...string) *Tags {
	var all []models.Tag
	for _, name := range names {
		all = append(all, models.Tag{Name: name})
	}
	return &Tags{NewView(all...)}
}

// Hidden promotes the same methods over an element type of this package that no other can name.
type Hidden struct{ *View[*secret] }

type secret struct{ n string }

func (s *secret) ID() string { return "secret " + s.n }

func NewHidden(names ...string) *Hidden {
	var all []*secret
	for _, name := range names {
		all = append(all, &secret{name})
	}
	return &Hidden{NewView(all...)}
}

func (h *Hidden) Count() int { return len(h.Items()) }

// Box takes no witness, and Texts holds it over a type whose C# name is in lower case.
type Box[T any] struct{ V T }

func (b *Box[T]) Get() (T, bool) { return b.V, true }

type Texts struct{ Box[string] }
