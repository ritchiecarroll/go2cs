// Type parameters named like C#'s reserved type names, beside fields, locals and functions of those names.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type rec struct {
	record          string
	union           int
	closed          bool
	safe, extension int
}

func (r rec) rec() string { return r.record }

type holder[record any, union comparable] struct {
	record record
	union  map[union]record
}

func (h *holder[record, union]) put(k union, v record) record {
	if h.union == nil {
		h.union = map[union]record{}
	}
	h.union[k] = v
	h.record = v
	if len(h.union) > 0 {
		record := h.record
		return record
	}
	return v
}

func first[record any](xs ...record) (record, int) {
	var zero record
	if len(xs) == 0 {
		return zero, 0
	}
	return xs[0], len(xs)
}

func three[closed, safe, extension any](a closed, b safe, c extension) string {
	return fmt.Sprint(a, b, c)
}

func un(a, b int) int { return a + b }
func sf() string      { return "safe" }

func locals() string {
	record, closed, extension := 1, true, "e"
	return fmt.Sprint(record, closed, extension, sf())
}

type iface[extension any] interface{ ext() extension }
type impl struct{}

func (impl) ext() string { return "x" }

func use[extension any](i iface[extension]) extension { return i.ext() }

func main() {
	r := rec{record: "r", union: 1, closed: true, safe: 2, extension: 3}
	fmt.Printf("%+v %s\n", r, r.rec())
	h := &holder[string, int]{}
	fmt.Println(h.put(1, "a"), h.put(2, "b"), h.record, len(h.union), h.union[1])
	fmt.Println(first(1, 2, 3))
	fmt.Println(first[string]())
	fmt.Println(three(1, "s", 2.5), un(1, 2), locals(), use[string](impl{}))
	fmt.Printf("%T %T\n", h, r)
	j, err := json.Marshal(struct {
		Record string `json:"record"`
		union  int
	}{r.record, r.union})
	fmt.Println(string(j), err, reflect.TypeOf(r).Field(0).Name, reflect.TypeOf(*h).Field(1).Name, reflect.ValueOf(r).NumField())
}
