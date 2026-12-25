package store

type node struct{ N int }

type Base struct{ node }

type Two struct {
	*node
	M map[string]node
}

func (n node) Get() int { return n.N }
func Make() (Base, Two) { return Base{node{1}}, Two{&node{2}, map[string]node{"a": {3}}} }
