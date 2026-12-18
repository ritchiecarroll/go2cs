// Package lib holds the generic types ExportedFieldTypeArgUnexported instantiates over its own unexported types.
package lib

// Box is a generic struct from another package.
type Box[T any] struct {
	items []T
	Tag   string
}

func (b *Box[T]) Put(v T) { b.items = append(b.items, v) }
func (b Box[T]) Len() int { return len(b.items) }
func (b Box[T]) At(i int) T { return b.items[i] }
