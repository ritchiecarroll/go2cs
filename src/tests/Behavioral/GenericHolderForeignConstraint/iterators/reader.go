package iterators

import rows "GenericHolderForeignConstraint/text"

// Reader is a generic INTERFACE whose type parameter is constrained by another package's type, imported under another
// name: the classes that go2cs-gen writes for it repeat the constraint in a file of their own.
type Reader[R rows.Row[R, E], E any] interface {
	Read(R) E
	Sum(rows ...R) int
}

// Walker's constraint is a plain union of the other package.
type Walker[T rows.Text] interface{ Walk(T) int }

func ReadBy[R rows.Row[R, E], E any](by any, row R) (e E, ok bool) {
	reader, ok := by.(Reader[R, E])

	if ok {
		e = reader.Read(row)
	}

	return e, ok
}

func WalkBy[T rows.Text](by any, text T) int {
	switch walker := by.(type) {
	case Walker[T]:
		return walker.Walk(text)
	default:
		return -1
	}
}
