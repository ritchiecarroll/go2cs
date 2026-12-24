package main

import (
	"encoding/json"
	"fmt"
	"time"

	"StructTypeParamConversion/stclib"
)

// times is the constraint of the Azure SDK's populateTime and unpopulateTime.
type times interface {
	stclib.PlainDate | stclib.Seconds
}

func put[T times](m map[string]any, k string, t *time.Time) {
	n := T(*t)
	m[k] = &n
}

func get[T times](data string, t **time.Time) error {
	var aux T

	if err := json.Unmarshal([]byte(data), &aux); err != nil {
		return err
	}

	n := time.Time(aux)
	*t = &n

	return nil
}

type own stclib.Pt

func (o own) String() string { return fmt.Sprintf("own(%d, %d)", o.X, o.Y) }

type celsius struct{ X, Y int }

type point struct{ X, Y int }

func swap[A, B own | celsius | stclib.Pt](a A) B {
	p := stclib.Pt(a)
	p.X, p.Y = p.Y, p.X

	return B(p)
}

func direct[A, B own | celsius | stclib.Pt](a A) B { return B(a) }

func double[T ~struct{ X, Y int }](v T) T {
	p := point(v)

	return T(point{p.X * 2, p.Y * 2})
}

type board stclib.Grid

// first writes to what the conversion made: the operand's array keeps its elements.
func first[G board | stclib.Grid](g *G) stclib.Grid {
	c := stclib.Grid(*g)
	c.Cells[0] = 100
	c.In.X = 200

	return c
}

func back[G board | stclib.Grid](c stclib.Grid) (G, stclib.Grid) {
	g := G(c)
	c.Cells[1] = 300

	return g, c
}

type cell[T any] struct{ V T }

type slot[T any] struct{ V T }

// refill converts between two generic structs whose type argument can be an array.
func refill[T any](c cell[T], change func(*cell[T])) (slot[T], cell[T]) {
	s := slot[T](c)
	change(&c)

	return s, c
}

func main() {
	d := time.Date(2026, 12, 24, 19, 50, 7, 0, time.UTC)
	m := map[string]any{}
	put[stclib.PlainDate](m, "date", &d)
	put[stclib.Seconds](m, "seconds", &d)

	d = d.AddDate(1, 0, 0)
	b, err := json.Marshal(m)
	fmt.Println(string(b), err)
	fmt.Printf("%T %T\n", m["date"], m["seconds"])

	var t *time.Time
	fmt.Println(get[stclib.PlainDate](`"2020-02-03"`, &t), t)
	fmt.Println(get[stclib.Seconds](`"41"`, &t), t)
	fmt.Println(get[stclib.Seconds](`"x"`, &t) != nil, t)

	p := swap[own, stclib.Pt](own{1, 2})
	fmt.Printf("%T %v\n", p, p)

	o := swap[stclib.Pt, own](p)
	fmt.Printf("%T %v\n", o, o)

	c := direct[own, celsius](o)
	fmt.Printf("%T %v %T %v\n", c, c, double(c), double(o))
	fmt.Printf("%T %v\n", any(double(struct{ X, Y int }{3, 4})), double(struct{ X, Y int }{3, 4}))

	g := board{Cells: [3]int{1, 2, 3}, In: stclib.Pt{X: 4}, Name: "g"}
	fmt.Println(first(&g), g)

	h, k := back[board](stclib.Grid{Cells: [3]int{5, 6, 7}, Name: "h"})
	fmt.Printf("%T %v %v\n", h, h, k)

	s, e := refill(cell[[2]int]{V: [2]int{1, 2}}, func(c *cell[[2]int]) { c.V[0] = 3 })
	fmt.Println(s, e)
}
