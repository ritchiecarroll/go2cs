package tablelib

type Table[K comparable, V any] struct {
	Rows []struct {
		Key K
		Val V
	}
	Last struct{ Val V }
}

func (t *Table[K, V]) Add(k K, v V) {
	t.Rows = append(t.Rows, struct {
		Key K
		Val V
	}{k, v})
	t.Last.Val = v
}
