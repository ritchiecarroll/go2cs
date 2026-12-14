// Package cache has client-go tools/cache's NewTypedSharedIndexInformer shape: inside a generic function, a pointer
// to a local generic struct is returned as a local generic interface over the function's own type parameter, and the
// struct's type parameter carries a shape witness (its constraint holds comparable beside a method).
package cache

import "strings"

type Object interface {
	comparable

	GetName() string
}

// Informer is the non-generic interface both the struct and the generic interface embed.
type Informer interface {
	Run() string
}

type informer struct{ name string }

func (i *informer) Run() string { return "run " + i.name }

func NewInformer(name string) Informer { return &informer{name: name} }

// Item's methods call T's, so it carries the witness; the generic interface hands T to it, as client-go's
// TypedSharedIndexInformer hands T to TypedResourceEventHandler and on to DeletedObject.
type Item[T Object] struct{ Obj T }

func (i Item[T]) Key() string { return "key/" + i.Obj.GetName() }

// TypedInformer is the generic interface, over the struct's own type parameter.
type TypedInformer[T Object] interface {
	Informer

	AddTyped(obj T)
	First() Item[T]
	Names() string
}

// typedInformer's methods are value-receiver methods, so its pointer reaches them through the box.
type typedInformer[T Object] struct {
	Informer

	items *[]T
}

func (s typedInformer[T]) AddTyped(obj T) { *s.items = append(*s.items, obj) }

func (s typedInformer[T]) First() Item[T] { return Item[T]{Obj: (*s.items)[0]} }

func (s typedInformer[T]) Names() string {
	names := make([]string, 0, len(*s.items))

	for _, obj := range *s.items {
		names = append(names, obj.GetName())
	}

	return strings.Join(names, ";")
}

func NewTypedInformer[T Object](informer Informer) TypedInformer[T] {
	return &typedInformer[T]{Informer: informer, items: new([]T)}
}

// NewValueTypedInformer returns the struct BY VALUE as the same interface: the value form of the record.
func NewValueTypedInformer[T Object](informer Informer) TypedInformer[T] {
	return typedInformer[T]{Informer: informer, items: new([]T)}
}
