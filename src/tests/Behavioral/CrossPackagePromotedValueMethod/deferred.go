package main

import (
	"fmt"
	"reflect"
	"time"
)

// A deferred or spawned call of the promoted method saves its receiver at the statement. The receiver written is the
// embedded struct of the other package, `r.Time`, so the copy is one of that struct: the array beside it, which makes the
// outer struct need a clone, is no part of it.

type Record struct {
	id [2]int
	time.Time
}

// The crossing is the second hop, and the array is beside the first.
type Entry struct {
	Record
	n int
}

type stampPtr struct {
	id [2]int
	*time.Time
}

// Generic, with the array over its type parameter.
type Keyed[K any] struct {
	id [2]K
	time.Time
}

// SetInt has a value receiver and no result.
type slot struct {
	id [2]int
	reflect.Value
}

// The same-package control: the forwarder takes the outer struct, whose copy has the array.
type sums struct{ n [2]int }

func (s sums) show(what string) { fmt.Println(what, s.n) }

type holder struct {
	id [2]int
	sums
}

var next = time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)

// AppendFormat writes into the buffer it is given, so the test sees what the deferred call read.
func seen(b []byte) string { return string(b[:4]) }

func deferredValue() (b []byte) {
	b = make([]byte, 0, 40)
	defer func() { fmt.Println("value", seen(b[:40]), seen(b[10:40])) }()
	r := Record{Time: base}
	e := Entry{Record: r}
	defer r.AppendFormat(b, "2006")
	defer e.AppendFormat(b[10:10], "2006")
	r.Time, e.Time = next, next
	return b
}

func deferredParameter(r Record, p *Record) (b []byte) {
	b = make([]byte, 0, 40)
	defer func() { fmt.Println("parameter", seen(b[:40]), seen(b[10:40])) }()
	defer r.AppendFormat(b, "2006")
	defer p.AppendFormat(b[10:10], "2006")
	r.Time, p.Time = next, next
	return b
}

func (r Record) deferredReceiver() (b []byte) {
	b = make([]byte, 0, 40)
	defer func() { fmt.Println("receiver", seen(b[:40])) }()
	defer r.AppendFormat(b, "2006")
	r.Time = next
	return b
}

func deferredElement() (b []byte) {
	b = make([]byte, 0, 40)
	defer func() { fmt.Println("element", seen(b[:40]), seen(b[10:40]), seen(b[20:40])) }()
	s := []Record{{Time: base}}
	m := map[string]Entry{"a": {Record: s[0]}}
	t := base
	x := stampPtr{Time: &t}
	defer s[0].AppendFormat(b, "2006")
	defer m["a"].AppendFormat(b[10:10], "2006")
	defer x.AppendFormat(b[20:20], "2006")
	s[0].Time, t = next, next
	m["a"] = Entry{}
	return b
}

func deferredGeneric[K any](k K) (b []byte) {
	b = make([]byte, 0, 40)
	defer func() { fmt.Println("generic", seen(b[:40]), seen(b[10:40])) }()
	x := Keyed[K]{id: [2]K{k, k}, Time: base}
	p := &x
	defer x.AppendFormat(b, "2006")
	defer p.AppendFormat(b[10:10], "2006")
	x.Time = next
	return b
}

func noResult() {
	first, second, third := 1, 2, 3
	func() {
		s := slot{Value: reflect.ValueOf(&first).Elem()}
		p := &s
		defer s.SetInt(10)
		s.Value = reflect.ValueOf(&second).Elem()
		defer p.SetInt(20)
		s.Value = reflect.ValueOf(&third).Elem()
	}()
	fmt.Println("no result", first, second, third)
}

func spawned() {
	r := Record{Time: base}
	p := &r
	k := Keyed[string]{Time: base}
	var years [3]int
	var saved [3]reflect.Value

	for i := range years {
		saved[i] = reflect.ValueOf(&years[i]).Elem()
	}

	go r.AppendFormat(nil, "2006")
	go p.AppendFormat(nil, "2006")
	go k.AppendFormat(nil, "2006")

	s := slot{Value: saved[0]}
	go s.SetInt(2026)
	s.Value = saved[1]
	q := &s
	go q.SetInt(2027)
	s.Value = saved[2]

	r.Time, k.Time = next, next
	time.Sleep(50 * time.Millisecond)
	fmt.Println("spawned", years, r.Year(), k.Year())
}

func methodValue() {
	r := Record{Time: base}
	year := r.Year
	r.Time = next
	fmt.Println("method value", year(), r.Year())
}

func control() {
	h := holder{sums: sums{[2]int{1, 2}}}
	defer h.show("control")
	h.n[0] = 9
}

func deferredCalls() {
	deferredValue()
	r := Record{Time: base}
	deferredParameter(r, &r)
	Record{Time: base}.deferredReceiver()
	deferredElement()
	deferredGeneric(1)
	deferredGeneric("k")
	noResult()
	spawned()
	methodValue()
	control()
}
