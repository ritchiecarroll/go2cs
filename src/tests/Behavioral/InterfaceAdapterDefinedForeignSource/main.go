package main

import (
	"fmt"

	"InterfaceAdapterDefinedForeignSource/lib"
)

// List is a defined interface over a foreign interface (apimachinery's `type List metav1.ListInterface`).
type List lib.ListInterface

// ListAccessor hands back the local defined interface.
type ListAccessor interface {
	GetListMeta() List
}

type holder struct{ m *lib.ListMeta }

func (h holder) GetListMeta() List {
	if h.m == nil {
		return nil
	}
	return h.m
}

func commonOf(l List) lib.Common { return l }

func accessor(obj any) (lib.Common, string) {
	switch t := obj.(type) {
	case List:
		return t, "List"
	case ListAccessor:
		if m := t.GetListMeta(); m != nil {
			return m, "ListAccessor"
		}
		return nil, "ListAccessor nil"
	default:
		return nil, "none"
	}
}

func main() {
	m := &lib.ListMeta{SelfLink: "/self", Continue: "next"}
	c := commonOf(m)
	fmt.Println("common:", c.GetSelfLink())

	l, ok := c.(List)
	fmt.Println("back to List:", ok, l.GetContinue())

	var nl List
	fmt.Println("nil List converts to nil Common:", commonOf(nl) == nil)

	for _, obj := range []any{m, holder{m}, holder{}, 42} {
		c, how := accessor(obj)
		if c == nil {
			fmt.Println(how, "-> nil")
			continue
		}
		fmt.Println(how, "->", c.GetSelfLink())
	}
}
