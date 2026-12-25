package main

import "fmt"

type Rec struct {
	A int
	B [2]int
}
type Recs []struct {
	A int
	B [2]int
}

func main() {
	var recs Recs
	rec := Rec{1, [2]int{2, 3}}
	recs = append(recs, rec, Rec{4, [2]int{5, 6}})
	rec.A = 10
	rec.B[0] = 20
	fmt.Println(recs, rec)
	recs[0].B[1] = 30
	fmt.Println(recs[0], rec, len(recs))
}
