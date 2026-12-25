package main

import "fmt"

type A struct{ In struct{ X int } }
type B struct{ In struct{ X int } }
type C struct{ In struct{ X int } }
type PA struct{ P *struct{ S string } }
type PB struct{ P *struct{ S string } }
type DA struct{ In struct{ Mid struct{ Z int } } }
type DB struct{ In struct{ Mid struct{ Z int } } }
type GA[T any] struct{ In struct{ V T } }
type GB[T any] struct{ In struct{ V T } }
type RA struct{ In struct{ Arr [2]int } }
type RB struct{ In struct{ Arr [2]int } }
type TA struct {
	In struct {
		X int `json:"x"`
	}
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func takeB(b B) int { return b.In.X }
func giveA(b B) A   { return A(b) }

func main() {
	a := A{}
	a.In.X = 1
	b := B(a)
	b.In.X++
	c := C(b)
	c.In.X++
	line(1, a, b, c, A(c), B(A(c)))
	pa := PA{P: &struct{ S string }{"s"}}
	pb := PB(pa)
	pb.P.S += "!"
	line(2, *pa.P, *pb.P, pa.P == pb.P)
	da := DA{}
	da.In.Mid.Z = 5
	db := DB(da)
	db.In.Mid.Z++
	line(3, da, db, DA(db))
	ga := GA[string]{}
	ga.In.V = "g"
	gb := GB[string](ga)
	gb.In.V += "+"
	line(4, ga, gb, GA[string](gb))
	ra := RA{}
	ra.In.Arr = [2]int{1, 2}
	rb := RB(ra)
	rb.In.Arr[0] = 9
	line(5, ra, rb)
	ta := TA(a)
	ta.In.X = 7
	line(6, a, ta, A(ta))
	pp := (*B)(&a)
	pp.In.X = 50
	line(7, a, *pp)
	w := (struct{ In struct{ X int } })(a)
	w.In.X++
	var x struct{ In struct{ X int } } = a
	x.In.X = 99
	line(8, a, w, x, A(w), B(x))
	line(9, takeB(B(a)), giveA(b), []B{B(a), B(A(c))}, map[string]A{"k": A(b)})
	var i any = B(a)
	_, isB := i.(B)
	_, isA := i.(A)
	line(10, isB, isA, fmt.Sprintf("%T %v", i, i))
}
