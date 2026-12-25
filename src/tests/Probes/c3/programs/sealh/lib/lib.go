package lib

type T struct{}

func (T) m() {}

type I interface{ m() }

func IsSealed(v any) bool {
	_, ok := v.(I)
	return ok
}

type U struct{}

func (U) n() int { return 1 }

type J interface{ n() int }

func IsMarked(v any) bool {
	_, ok := v.(J)
	return ok
}

type Q struct{ C int }

func (q *Q) m() {}
