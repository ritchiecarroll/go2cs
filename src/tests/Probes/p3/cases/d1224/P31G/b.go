package main

type recB struct {
	Tags map[string][]struct {
		K string
		V int
	}
	Pick func(struct{ In int }) struct{ Out int }
	Deep struct{ Mid struct{ Leaf []int } }
	Ch   chan struct{ Msg string }
	Arr  [2]struct{ A, B int }
	Ptr  *struct{ P int }
	If   interface{ Sum() int }
}

type Pub struct {
	Arr [2]struct{ A, B int }
	Ptr *struct{ P int }
}

func tags(key string, value int) map[string][]struct {
	K string
	V int
} {
	var raw recB
	raw.Tags = make(map[string][]struct {
		K string
		V int
	}, 1)
	raw.Tags[key] = append(raw.Tags[key], struct {
		K string
		V int
	}{key, value})
	return raw.Tags
}

func (b recB) first() struct{ A, B int } { return b.Arr[0] }

func fill(a *recA, b recB) struct{ Mid struct{ Leaf []int } } {
	a.Deep = b.Deep
	a.Deep.Mid.Leaf = append(a.Deep.Mid.Leaf, 30)
	a.Ptr, a.Ch = b.Ptr, b.Ch
	return a.Deep
}

func both(a recA, b recB) int {
	total := 0
	for _, each := range [][2]struct{ A, B int }{a.Arr, b.Arr} {
		total += each[0].A + each[1].B
	}
	for _, p := range []*struct{ P int }{a.Ptr, b.Ptr} {
		total += p.P
	}
	return total + a.If.Sum() + b.If.Sum()
}
