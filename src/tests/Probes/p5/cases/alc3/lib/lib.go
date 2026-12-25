package lib

import "strings"

type Sizer = interface{ Size() int }

func Total[T Sizer](items ...T) int {
	n := 0
	for _, item := range items {
		n += item.Size()
	}
	return n
}

func First[T Sizer](a, b T) T {
	if a.Size() < b.Size() {
		return a
	}
	return b
}

type Holder[T Sizer] struct{ Item T }

func (h Holder[T]) Size() int { return h.Item.Size() }

func Hold[T Sizer](item T) Holder[T] { return Holder[T]{item} }

func Join[T Sizer](sep string, items []T) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = strings.Repeat("x", item.Size())
	}
	return strings.Join(parts, sep)
}
