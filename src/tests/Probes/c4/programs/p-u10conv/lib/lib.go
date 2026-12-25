package lib

type Conv[A, B any] interface{ Do(A) B }
type Fixed[T any] struct{ N int }

func (f Fixed[T]) Do(T) int { return f.N }
