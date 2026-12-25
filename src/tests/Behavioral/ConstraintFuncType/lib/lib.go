package lib

// Filter returns a sequence of seq's own type, as github.com/samber/lo/it writes it.
func Filter[T any, I ~func(func(T) bool)](seq I, keep func(T) bool) I {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Option changes a T.
type Option[T any] interface{ ~func(*T) }

// Build applies the options to a new T.
func Build[T any, O Option[T]](options ...O) *T {
	t := new(T)
	for _, option := range options {
		option(t)
	}
	return t
}
