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
}
