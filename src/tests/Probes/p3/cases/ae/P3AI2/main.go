package main

import "fmt"

type Rec struct {
	A int
	B [2]int
	S []int
}
type Recs []struct {
	A int
	B [2]int
	S []int
}
type holder struct {
	r  Rec
	rs []Rec
	m  map[string]Rec
}

var global = Rec{1, [2]int{1, 1}, []int{1}}

func (h *holder) get() Rec { return h.r }

func main() {
	var recs Recs
	r := Rec{2, [2]int{2, 2}, []int{2}}
	recs = append(recs, r)
	r.A, r.B[0], r.S[0] = 100, 100, 100
	h := &holder{r: Rec{3, [2]int{3, 3}, []int{3}}, rs: []Rec{{4, [2]int{4, 4}, []int{4}}}, m: map[string]Rec{"k": {5, [2]int{5, 5}, []int{5}}}}
	recs = append(recs, h.r, h.rs[0], h.m["k"], h.get())
	h.r.B[0] = 100
	h.rs[0].B[0] = 100
	h.rs[0].S[0] = 100
	recs = append(recs, global)
	global.B[0] = 100
	pr := &h.rs[0]
	recs = append(recs, *pr)
	pr.B[1] = 200
	var x any = Rec{7, [2]int{7, 7}, nil}
	recs = append(recs, x.(Rec))
	fmt.Println(recs, recs[7].S == nil)
	for i := range recs {
		recs[i].B[1] = -1
		recs[i].A = -1
	}
	fmt.Println(r, h.r, h.rs, h.m, global, x)
}
