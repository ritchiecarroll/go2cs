package main

import "fmt"

// A constraint that holds comparable beside methods, instantiated with a POINTER (client-go's cache.Object over
// *metav1.ObjectMeta). T stays the pointer, so a type assertion, == against a typed-nil zero and a stored T all keep
// Go's pointer identity.
type Object interface {
	comparable

	GetName() string
}

type Meta struct{ Name string }

func (m *Meta) GetName() string { return m.Name }

type Tag string

func (t Tag) GetName() string { return "tag:" + string(t) }

// Handler mirrors client-go's typedResourceEventHandler: it takes untyped values and asserts them to T.
type Handler[T Object] struct {
	items []T
}

func (h *Handler[T]) Add(obj any) {
	h.items = append(h.items, obj.(T))
}

func (h *Handler[T]) Names() []string {
	var names []string
	for _, item := range h.items {
		names = append(names, Deleted[T]{Obj: item}.Name())
	}
	return names
}

// Deleted mirrors client-go's DeletedObject: a value-receiver method compares T against its zero value.
type Deleted[T Object] struct {
	Obj T
}

func (d Deleted[T]) Name() string {
	var null T
	if d.Obj == null {
		return "<none>"
	}
	return d.Obj.GetName()
}

func main() {
	h := &Handler[*Meta]{}
	a := &Meta{Name: "a"}
	h.Add(a)
	h.Add((*Meta)(nil))
	h.Add(a)
	fmt.Println(h.Names(), h.items[0] == h.items[2], h.items[1] == nil)

	a.Name = "b"
	fmt.Println(h.Names())

	h.items[2].Name = "c"
	fmt.Println(a.Name, h.Names())

	t := &Handler[Tag]{}
	t.Add(Tag("x"))
	t.Add(Tag(""))
	fmt.Println(t.Names(), t.items[0] == Tag("x"))
}
