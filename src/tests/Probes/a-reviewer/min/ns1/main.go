// A nil slice or map whose elements are arrays, filled through a pointer that enters an interface somewhere
// else than where its type is written: helpers, generic functions, methods, closures, fields, elements, reflect,
// json, gob. One line a case; a panic is printed and the next case runs.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

var data = []byte("[[1,2],[3,4]]")

type Pts [][2]int
type Pair [2]int

type holder struct {
	v [][2]int
	n int
}

func (h *holder) dec() error     { return json.Unmarshal(data, &h.v) }
func (h *holder) ptr() *[][2]int { return &h.v }

type S struct {
	Pts [][2]int
	M   map[string][2]int
	P   *[][2]int
	N   [][]Pair
}

type Box[T any] struct{ V T }

type G struct {
	A [][2]int
	B map[int][][2]int
	C []Pair
}

func dec(p *[][2]int) error    { return json.Unmarshal(data, p) }
func decAny(p any) error       { return json.Unmarshal(data, p) }
func decAny2(p any) error      { return decAny(p) }
func decG[T any](p *T) error   { return json.Unmarshal(data, p) }
func decGV[T any]() (T, error) { var v T; err := json.Unmarshal(data, &v); return v, err }
func nilSl() [][2]int          { return nil }
func nilOf[T any]() T          { var z T; return z }
func tname(v any) string       { return fmt.Sprintf("%T", v) }
func elemLen(v any) int        { return reflect.TypeOf(v).Elem().Len() }
func tnameG[T any](v T) string { return fmt.Sprintf("%T %d", v, reflect.TypeOf(v).Elem().Len()) }
func zeroElem(v any) string    { return fmt.Sprint(reflect.Zero(reflect.TypeOf(v).Elem())) }
func ptrElemLen(p any) int     { return reflect.TypeOf(p).Elem().Elem().Len() }
func grow(p any) string {
	rv := reflect.ValueOf(p).Elem()
	rv.Set(reflect.MakeSlice(rv.Type(), 2, 2))
	rv.Index(1).Index(0).SetInt(5)
	return fmt.Sprint(rv.Interface(), rv.Index(0).Len())
}
func appendVia(p any, el any) string {
	rv := reflect.ValueOf(p).Elem()
	rv.Set(reflect.Append(rv, reflect.ValueOf(el)))
	return fmt.Sprint(rv.Interface(), rv.Len())
}

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	try("direct", func() string {
		x := [][2]int(nil)
		err := json.Unmarshal(data, &x)
		return fmt.Sprint(x, err, len(x), x[1][0], x[0] == [2]int{1, 2})
	})
	try("helper with the pointer type", func() string {
		var x [][2]int = nil
		err := dec(&x)
		return fmt.Sprint(x, err)
	})
	try("helper with any", func() string {
		x := [][2]int(nil)
		err := decAny(&x)
		return fmt.Sprint(x, err)
	})
	try("helper with any, two levels", func() string {
		x := nilSl()
		err := decAny2(&x)
		return fmt.Sprint(x, err)
	})
	try("generic helper, pointer to T", func() string {
		x := [][2]int(nil)
		err := decG(&x)
		return fmt.Sprint(x, err)
	})
	try("generic helper, T made inside", func() string {
		x, err := decGV[[][2]int]()
		y, err2 := decGV[Pts]()
		return fmt.Sprint(x, err, y, err2)
	})
	try("generic nil, then decoded", func() string {
		x := nilOf[[][2]int]()
		err := json.Unmarshal(data, &x)
		return fmt.Sprint(x, err)
	})
	try("method on a holder", func() string {
		h := &holder{}
		h.v = nil
		err := h.dec()
		return fmt.Sprint(h.v, err)
	})
	try("pointer from a method", func() string {
		h := holder{v: nil}
		err := json.Unmarshal(data, h.ptr())
		return fmt.Sprint(h.v, err)
	})
	try("closure", func() string {
		x := [][2]int(nil)
		d := func(p any) error { return json.Unmarshal(data, p) }
		e := func() error { return json.Unmarshal(data, &x) }
		var y [][2]int = nil
		return fmt.Sprint(d(&y), y, e(), x)
	})
	try("field set to nil", func() string {
		var s S
		s.Pts = nil
		err := json.Unmarshal(data, &s.Pts)
		ps := &s
		ps.N = nil
		err2 := json.Unmarshal([]byte("[[[1,2]],[[3,4],[5,6]]]"), &ps.N)
		return fmt.Sprint(s.Pts, err, s.N, err2)
	})
	try("element of a slice and of an array", func() string {
		a := make([][][2]int, 2)
		var arr [2][][2]int
		arr[1] = nil
		e1 := json.Unmarshal(data, &a[1])
		e2 := json.Unmarshal(data, &arr[1])
		return fmt.Sprint(a, e1, arr, e2)
	})
	try("element of a map of slices", func() string {
		m := map[string][][2]int{"a": nil}
		v := m["a"]
		err := json.Unmarshal(data, &v)
		m["a"] = v
		w := m["missing"]
		err2 := json.Unmarshal(data, &w)
		return fmt.Sprint(m, err, w, err2)
	})
	try("new and pointer to pointer", func() string {
		p := new([][2]int)
		e1 := json.Unmarshal(data, p)
		var pp *[][2]int
		e2 := json.Unmarshal(data, &pp)
		return fmt.Sprint(*p, e1, *pp, e2)
	})
	try("named types", func() string {
		var x Pts = nil
		y := []Pair(nil)
		e1 := json.Unmarshal(data, &x)
		e2 := json.Unmarshal(data, &y)
		return fmt.Sprint(x, e1, y, e2, y[1] == Pair{3, 4})
	})
	try("a pointer kept in any", func() string {
		x := [][2]int(nil)
		var target any = &x
		err := json.Unmarshal(data, target)
		return fmt.Sprint(x, err)
	})
	try("a pointer through a channel and a slice", func() string {
		x1, x2, x3 := [][2]int(nil), [][2]int(nil), [][2]int(nil)
		ch := make(chan *[][2]int, 1)
		ch <- &x1
		e1 := json.Unmarshal(data, <-ch)
		var errs []error
		for _, p := range []*[][2]int{&x2, &x3} {
			errs = append(errs, json.Unmarshal(data, p))
		}
		return fmt.Sprint(x1, e1, x2, x3, errs)
	})
	try("set to nil and decoded again", func() string {
		x := [][2]int(nil)
		e1 := json.Unmarshal(data, &x)
		a := fmt.Sprint(x)
		x = nil
		e2 := json.Unmarshal([]byte("[[7,8]]"), &x)
		b := fmt.Sprint(x)
		x = x[:0]
		e3 := json.Unmarshal(data, &x)
		return fmt.Sprint(a, e1, b, e2, x, e3)
	})
	try("short and long elements", func() string {
		x := [][2]int(nil)
		err := json.Unmarshal([]byte("[[1],[1,2,3],[]]"), &x)
		return fmt.Sprint(x, err)
	})
	try("other element types", func() string {
		a := [][3]string(nil)
		b := [][2][2]int(nil)
		c := [][2]struct{ A int }(nil)
		d := [][0]int(nil)
		e := [][1][]int(nil)
		e1 := json.Unmarshal([]byte(`[["a","b","c"],["d"]]`), &a)
		e2 := json.Unmarshal([]byte("[[[1,2],[3,4]],[[5,6]]]"), &b)
		e3 := json.Unmarshal([]byte(`[[{"A":1},{"A":2}]]`), &c)
		e4 := json.Unmarshal([]byte("[[],[]]"), &d)
		e5 := json.Unmarshal([]byte("[[[1,2,3]]]"), &e)
		return fmt.Sprint(a, e1, b, e2, c, e3, d, len(d), e4, e, e5)
	})
	try("slice of slices of arrays", func() string {
		x := [][][2]int(nil)
		err := json.Unmarshal([]byte("[[[1,2]],[[3,4],[5,6]],[]]"), &x)
		return fmt.Sprint(x, err, len(x[1]), x[1][1][0])
	})
	try("struct by pointer", func() string {
		var s S
		err := json.Unmarshal([]byte(`{"Pts":[[1,2]],"M":{"a":[3,4]},"P":[[5,6],[7,8]],"N":[[[9,9]]]}`), &s)
		return fmt.Sprint(s.Pts, s.M, *s.P, s.N, err)
	})
	try("generic box", func() string {
		var b Box[[][2]int]
		e1 := json.Unmarshal([]byte(`{"V":[[1,2]]}`), &b)
		var c Box[map[string][2]int]
		e2 := json.Unmarshal(data, &b.V)
		e3 := json.Unmarshal([]byte(`{"V":{"k":[5,6]}}`), &c)
		return fmt.Sprint(b, e1, e2, c, e3)
	})
	try("nil maps", func() string {
		m1 := map[string][2]int(nil)
		m2 := map[int][][2]int(nil)
		m3 := map[string][][2]int(nil)
		e1 := json.Unmarshal([]byte(`{"a":[1,2]}`), &m1)
		e2 := json.Unmarshal([]byte(`{"1":[[1,2]],"2":[]}`), &m2)
		e3 := decAny2(&m3)
		return fmt.Sprint(m1, e1, m2, e2, len(m3), e3 != nil, reflect.DeepEqual(m2, map[int][][2]int{1: {{1, 2}}, 2: {}}))
	})
	try("decoder", func() string {
		x := [][2]int(nil)
		d := json.NewDecoder(strings.NewReader("[[1,2]] [[3,4],[5,6]]"))
		e1 := d.Decode(&x)
		a := fmt.Sprint(x)
		x = nil
		e2 := d.Decode(&x)
		return fmt.Sprint(a, e1, x, e2)
	})
	try("gob", func() string {
		var buf bytes.Buffer
		in := G{A: [][2]int{{1, 2}, {3, 4}}, B: map[int][][2]int{1: {{5, 6}}}, C: []Pair{{7, 8}}}
		e1 := gob.NewEncoder(&buf).Encode(in)
		var out G
		out.A, out.B, out.C = nil, nil, nil
		e2 := gob.NewDecoder(&buf).Decode(&out)
		return fmt.Sprint(out, e1, e2, reflect.DeepEqual(in, out))
	})
	try("gob, a bare slice and a map with array keys", func() string {
		var buf bytes.Buffer
		e1 := gob.NewEncoder(&buf).Encode([][2]int{{1, 2}})
		x := [][2]int(nil)
		e2 := gob.NewDecoder(&buf).Decode(&x)
		buf.Reset()
		e3 := gob.NewEncoder(&buf).Encode(map[[2]int]string{{1, 2}: "a"})
		m := map[[2]int]string(nil)
		e4 := gob.NewDecoder(&buf).Decode(&m)
		return fmt.Sprint(x, e1, e2, m, e3, e4, m[[2]int{1, 2}])
	})
	try("reflect.New and Set", func() string {
		t := reflect.TypeOf([][2]int(nil))
		p := reflect.New(t)
		e1 := json.Unmarshal(data, p.Interface())
		x := [][2]int{{9, 9}}
		reflect.ValueOf(&x).Elem().Set(reflect.Zero(t))
		isNil := x == nil
		e2 := json.Unmarshal(data, &x)
		return fmt.Sprint(p.Elem().Interface(), e1, isNil, x, e2)
	})
	try("reflect on the nil value in another function", func() string {
		x := [][2]int(nil)
		var y Pts
		m := map[string][3]int(nil)
		return fmt.Sprint(tname(x), elemLen(x), tname(y), elemLen(y), tnameG(x), tnameG(y), zeroElem(x), zeroElem(m), ptrElemLen(&x), ptrElemLen(&m), tname(&x), tname(m))
	})
	try("reflect grows and appends through a pointer", func() string {
		x := [][2]int(nil)
		a := grow(&x)
		y := [][2]int(nil)
		b := appendVia(&y, [2]int{7, 8})
		var z Pts
		c := appendVia(&z, [2]int{1, 1})
		return fmt.Sprint(a, x, b, y, c, z)
	})
	try("map with array keys by reflect", func() string {
		m := map[[2]int]int(nil)
		rv := reflect.ValueOf(&m).Elem()
		rv.Set(reflect.MakeMap(rv.Type()))
		rv.SetMapIndex(reflect.ValueOf([2]int{1, 2}), reflect.ValueOf(5))
		k := reflect.New(rv.Type().Key()).Elem()
		return fmt.Sprint(m, m[[2]int{1, 2}], rv.Type().Key().Len(), k.Interface(), rv.MapIndex(k).IsValid())
	})
	try("marshal a nil slice of arrays", func() string {
		x := [][2]int(nil)
		b1, e1 := json.Marshal(x)
		b2, e2 := json.Marshal(S{})
		b3, e3 := json.Marshal(map[string][][2]int{"a": nil, "b": {{1, 2}}})
		return fmt.Sprint(string(b1), e1, string(b2), e2, string(b3), e3, fmt.Sprintf("%v %#v %T", x, x, x))
	})
}
