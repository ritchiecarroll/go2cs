package main

import (
	"encoding/json"
	"fmt"
	"time"

	"example.com/dt/lib"
)

type times interface {
	lib.PlainDate | lib.Unix | lib.RFC3339
}

type own lib.Pt
type own2 lib.Pt

type pts interface{ own | own2 | lib.Pt }

func put[T times](m map[string]any, k string, t *time.Time) {
	n := T(*t)
	m[k] = &n
}

func get[T times](data []byte, t **time.Time) error {
	var aux T
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	n := time.Time(aux)
	*t = &n
	return nil
}

func swap[A, B pts](a A) B { p := lib.Pt(a); p.X, p.Y = p.Y, p.X; return B(p) }

func direct[A, B pts](a A) B { return B(a) }

func main() {
	d := time.Date(2026, 12, 24, 19, 50, 7, 0, time.UTC)
	m := map[string]any{}
	put[lib.PlainDate](m, "date", &d)
	put[lib.Unix](m, "unix", &d)
	b, err := json.Marshal(m)
	fmt.Println(string(b), err)
	fmt.Printf("%T %T\n", m["date"], m["unix"])
	var back *time.Time
	fmt.Println(get[lib.PlainDate]([]byte(`"2020-02-03"`), &back), back)
	fmt.Println(get[lib.Unix]([]byte(`"41"`), &back), back)
	d = d.AddDate(1, 0, 0)
	b, err = json.Marshal(m)
	fmt.Println(string(b), err)
	q := swap[own, lib.Pt](own{1, 2})
	fmt.Printf("%T %v\n", q, q)
	r := swap[lib.Pt, own2](q)
	fmt.Printf("%T %v\n", r, r)
	fmt.Printf("%T\n", any(direct[own, own2](own{3, 4})))
}
