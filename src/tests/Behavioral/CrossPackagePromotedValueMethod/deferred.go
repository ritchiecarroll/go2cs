package main

import (
	"fmt"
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

func spawned() {
	b := make([]byte, 40)
	r := Record{Time: base}
	go r.AppendFormat(b[:0], "2006")
	r.Time = next
	time.Sleep(20 * time.Millisecond)
	fmt.Println("spawned", r.Year())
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
	spawned()
	methodValue()
	control()
}
