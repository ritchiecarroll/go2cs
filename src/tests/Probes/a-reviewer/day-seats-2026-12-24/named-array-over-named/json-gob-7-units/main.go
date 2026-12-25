// A type defined over another NAMED array through encoding/json and encoding/gob, both ways.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
)

type E [3]int
type E2 E
type M [2][3]int
type M2 M
type ID [4]byte
type MyID ID

func (e E2) Sum() int { return e[0] + e[1] + e[2] }

type holder struct {
	F  E2            `json:"f"`
	P  *E2           `json:"p"`
	A  [2]E2         `json:"a"`
	S  [][2]E2       `json:"s"`
	Mp map[string]E2 `json:"mp"`
	G  M2            `json:"g"`
	ID MyID          `json:"id"`
	E  E             `json:"e"`
}

type keyed struct {
	K map[E2]E2
	L []E2
}

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func js(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "ERR " + err.Error()
	}
	return string(b)
}

func main() {
	a := E2{1, 2, 3}
	h := holder{F: a, P: &a, A: [2]E2{a, {4, 5, 6}}, S: [][2]E2{{a, a}}, Mp: map[string]E2{"k": a}, G: M2{{1, 2, 3}, {4, 5, 6}}, ID: MyID{9, 8, 7, 6}, E: E{7, 8, 9}}
	show("01 json out", func() string {
		return js(a) + " | " + js([2]E2{a}) + " | " + js([][2]E2{{a, a}}) + " | " + js(map[string]E2{"k": a}) + " | " + js(&a) + " | " + js(M2{{1}}) + " | " + js(MyID{1, 2}) + " | " + js(E(a))
	})
	show("02 json out, the holder", func() string { return js(h) })
	show("03 json in", func() string {
		var x E2
		var arr [2]E2
		var s [][2]E2
		var m map[string]E2
		var g M2
		var id MyID
		e1 := json.Unmarshal([]byte("[4,5,6]"), &x)
		e2 := json.Unmarshal([]byte("[[1,2,3],[7,8,9]]"), &arr)
		e3 := json.Unmarshal([]byte("[[[1,2,3],[4,5,6]],[[0,0,1],[9]]]"), &s)
		e4 := json.Unmarshal([]byte(`{"a":[1,1,1],"b":[2,2]}`), &m)
		e5 := json.Unmarshal([]byte("[[1,2,3],[4,5,6]]"), &g)
		e6 := json.Unmarshal([]byte("[1,2,3,4]"), &id)
		e7 := json.Unmarshal([]byte("[1,2,3,4,5]"), &x)
		e8 := json.Unmarshal([]byte(`"no"`), &x)
		return fmt.Sprint(x, arr, s, m, g, id, " ", e1, e2, e3, e4, e5, e6, e7, " ", e8, " ", x.Sum())
	})
	show("04 json both ways, the holder", func() string {
		var back holder
		err := json.Unmarshal([]byte(js(h)), &back)
		back.P[0] = 77
		return fmt.Sprint(err, " ", back.F, *back.P, back.A, back.S, back.Mp, back.G, back.ID, back.E, " ", a, " ", js(back) == js(h))
	})
	show("05 gob both ways", func() string {
		var buf bytes.Buffer
		enc := gob.NewEncoder(&buf)
		e1 := enc.Encode(a)
		e2 := enc.Encode([][2]E2{{a, {4, 5, 6}}})
		e3 := enc.Encode(keyed{K: map[E2]E2{a: {9, 9, 9}}, L: []E2{a, a}})
		e4 := enc.Encode(M2{{1, 2, 3}, {4, 5, 6}})
		e5 := enc.Encode(MyID{1, 2, 3, 4})
		n := buf.Len()
		dec := gob.NewDecoder(&buf)
		var x E2
		var s [][2]E2
		var k keyed
		var g M2
		var id MyID
		d1, d2, d3, d4, d5 := dec.Decode(&x), dec.Decode(&s), dec.Decode(&k), dec.Decode(&g), dec.Decode(&id)
		return fmt.Sprint(e1, e2, e3, e4, e5, " ", n, " ", d1, d2, d3, d4, d5, " ", x, s, k.K, k.L, g, id)
	})
	show("06 gob: written as E2, read as E and as [3]int; written as [3]int, read as E2", func() string {
		var buf bytes.Buffer
		gob.NewEncoder(&buf).Encode(a)
		raw := buf.Bytes()
		var e E
		var p [3]int
		d1 := gob.NewDecoder(bytes.NewReader(raw)).Decode(&e)
		d2 := gob.NewDecoder(bytes.NewReader(raw)).Decode(&p)
		var buf2 bytes.Buffer
		gob.NewEncoder(&buf2).Encode([3]int{7, 8, 9})
		var x E2
		d3 := gob.NewDecoder(&buf2).Decode(&x)
		var four [4]int
		d4 := gob.NewDecoder(bytes.NewReader(raw)).Decode(&four)
		return fmt.Sprint(d1, d2, d3, " ", e, p, x, " ", d4)
	})
	show("07 gob through an interface field", func() string {
		gob.Register(E2{})
		gob.Register([2]E2{})
		type wrap struct{ V any }
		var buf bytes.Buffer
		e1 := gob.NewEncoder(&buf).Encode([]wrap{{a}, {[2]E2{a, a}}})
		var back []wrap
		d1 := gob.NewDecoder(&buf).Decode(&back)
		return fmt.Sprintf("%v %v %T %v %T %v", e1, d1, back[0].V, back[0].V, back[1].V, back[1].V)
	})
}
