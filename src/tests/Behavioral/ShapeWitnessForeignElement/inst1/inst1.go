// Package inst1 instantiates shape's generics at elem's elements on its own.
package inst1

import (
	"ShapeWitnessForeignElement/elem"
	"ShapeWitnessForeignElement/shape"
)

func Box(p *elem.Item) any { return shape.Wrap(p) }

func TagBox(t elem.Tag) any { return shape.Wrap(t) }

func OwnBox(o *shape.Own) any { return shape.Wrap(o) }

func OwnValBox(v shape.OwnVal) any { return shape.Wrap(v) }

func NumGot(n elem.Num) int { return shape.Holder[elem.Num, int]{V: n}.Got() }

// Is reports whether x holds the same instantiated type this package mints.
func Is(x any) (string, bool) {
	switch b := x.(type) {
	case shape.Box[*elem.Item]:
		return b.Label(), true
	case shape.Box[elem.Tag]:
		return b.Label(), true
	case shape.Box[*shape.Own]:
		return b.Label(), true
	case shape.Box[shape.OwnVal]:
		return b.Label(), true
	}
	return "", false
}

func Describe(p *elem.Item) string { return shape.Describe(p) }

func IdentInline(i elem.Item) string { return shape.IdentInline(i) }

func Ident(i elem.Item) string { return shape.Ident(i) }

func SlotName(i elem.Item) (int, string) {
	s := shape.Slot[elem.Item, *elem.Item]{V: i}
	return s.Size(), s.Ptr().Name()
}
