// A [][2]int that is nil names its element's length nowhere but in its static type. Reflection behind its address has
// to know it all the same: encoding/json built elements of length 0 and reported no error. Each line decodes into a
// nil that arrived another way. The later lines hold the array under two containers, and compare the types reflection
// gives one Go type along its routes.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
)

type grid [][2]int

type rec struct {
	F [][2]int
	N [][][2]float64
	M map[string][][3]int
}

var (
	doc    = []byte(`[[1,2],[3,4]]`)
	nested = []byte(`[[[1,2]],[[3,4],[5,6]]]`)
	global = [][2]int(nil)
)

func none() [][2]int          { return nil }
func pair() ([][2]int, error) { return nil, nil }

func named() (r [][2]int, err error) {
	defer func() { fmt.Println("deferred", r, err) }()
	err = json.Unmarshal(doc, &r)
	return
}

func param(x [][2]int) {
	err := json.Unmarshal(doc, &x)
	fmt.Println("parameter", x, err)
}

func variadic(xs ...[2]int) {
	err := json.Unmarshal(doc, &xs)
	fmt.Println("variadic", xs, err)
}

func through(p *[][2]int) error { return json.Unmarshal(doc, p) }

func (r *rec) load() error { return json.Unmarshal(doc, &r.F) }

func sites() {
	conv := [][2]int(nil)
	err := json.Unmarshal(doc, &conv)
	fmt.Println("conversion", conv, err)

	param(nil)
	variadic()
	fmt.Println(named())

	result := none()
	err = json.Unmarshal(doc, &result)
	fmt.Println("result", result, err)

	first, _ := pair()
	err = json.Unmarshal(doc, &first)
	fmt.Println("result of two", first, err)

	var assigned [][2]int
	assigned = none()
	err = json.Unmarshal(doc, &assigned)
	fmt.Println("assignment", assigned, err)

	cleared := [][2]int{{9, 9}}
	var held any = &cleared
	cleared = nil
	err = json.Unmarshal(doc, held)
	fmt.Println("cleared", cleared, err)

	r := rec{F: none()}
	err = json.Unmarshal(doc, &r.F)
	fmt.Println("field", r.F, err)

	pr := &rec{F: none()}
	err = pr.load()
	fmt.Println("field through a pointer", pr.F, err)

	elems := make([][][2]int, 1)
	err = json.Unmarshal(doc, &elems[0])
	fmt.Println("element", elems, err)

	var array [2][][2]int
	err = json.Unmarshal(doc, &array[1])
	fmt.Println("array element", array, err)

	entries := map[int][][2]int{1: nil}
	entry := entries[1]
	err = json.Unmarshal(doc, &entry)
	fmt.Println("map element", entry, err)

	for k, v := range entries {
		err = json.Unmarshal(doc, &v)
		fmt.Println("range", k, v, err)
	}

	captured := none()
	func() {
		err := json.Unmarshal(doc, &captured)
		fmt.Println("closure variable", captured, err)
	}()

	func(x [][2]int) {
		err := json.Unmarshal(doc, &x)
		fmt.Println("closure parameter", x, err)
	}(nil)

	ch := make(chan [][2]int, 1)
	ch <- nil
	received := <-ch
	err = json.Unmarshal(doc, &received)
	fmt.Println("received", received, err)

	var boxed any = none()
	asserted := boxed.([][2]int)
	err = json.Unmarshal(doc, &asserted)
	fmt.Println("asserted", asserted, err)

	switch x := boxed.(type) {
	case [][2]int:
		err = json.Unmarshal(doc, &x)
		fmt.Println("type switch", x, err)
	}

	err = json.Unmarshal(doc, &global)
	fmt.Println("package variable", global, err)

	defined := grid(nil)
	err = json.Unmarshal(doc, &defined)
	fmt.Println("defined type", defined, err)

	converted := none()
	err = json.Unmarshal(doc, (*grid)(&converted))
	fmt.Println("defined pointer", converted, err)

	target := none()
	err = through(&target)
	fmt.Println("pointer parameter", target, err)

	inner := none()
	p := &inner
	err = json.Unmarshal(doc, &p)
	fmt.Println("pointer to pointer", inner, err)
}

func kinds() {
	m := map[int][][2]int(nil)
	err := json.Unmarshal([]byte(`{"1":[[1,2]]}`), &m)
	fmt.Println("map of slices", m, err, reflect.DeepEqual(m, map[int][][2]int{1: {{1, 2}}}))

	arrays := map[string][2]int(nil)
	err = json.Unmarshal([]byte(`{"a":[1,2]}`), &arrays)
	fmt.Println("map of arrays", arrays, err)

	pointers := []*[2]int(nil)
	err = json.Unmarshal(doc, &pointers)
	fmt.Println("slice of pointers", *pointers[0], *pointers[1], err)

	deep := [][][2]int(nil)
	err = json.Unmarshal(nested, &deep)
	fmt.Println("nested nil", deep, err)

	live := [][][2]int{{{7, 7}}}
	err = json.Unmarshal(nested, &live)
	fmt.Println("nested live", live, err)

	var r rec
	err = json.Unmarshal([]byte(`{"F":[[1,2]],"N":[[[1.5,2]]],"M":{"k":[[1,2,3]]}}`), &r)
	fmt.Println("struct", r, err)

	var wire bytes.Buffer
	want := map[int][][2]int{1: {{1, 2}}}
	fmt.Println(gob.NewEncoder(&wire).Encode(want))
	got := map[int][][2]int(nil)
	err = gob.NewDecoder(&wire).Decode(&got)
	fmt.Println("gob", got, err, reflect.DeepEqual(got, want))
}

func types() {
	x, y := none(), [][2]int{{1, 2}}
	fmt.Println(reflect.TypeOf(&x).Elem() == reflect.TypeOf(x), reflect.TypeOf(&x) == reflect.TypeOf(&y), reflect.TypeOf(&x))
	fmt.Println(reflect.TypeOf(&x).Elem().Elem().Len(), reflect.MakeSlice(reflect.TypeOf(x), 2, 2))

	n := [][][2]float64{{{1, 2}}}
	field, _ := reflect.TypeOf(rec{}).FieldByName("N")
	fmt.Println(reflect.TypeOf(&n).Elem() == reflect.TypeOf(n), field.Type == reflect.TypeOf(n), field.Type == reflect.TypeFor[[][][2]float64]())
	fmt.Println(reflect.TypeOf([][][2]float64{}).AssignableTo(field.Type), reflect.TypeOf(n).AssignableTo(reflect.TypeOf(&n).Elem()), field.Type)

	m := map[string][][3]int{}
	entry, _ := reflect.TypeOf(rec{}).FieldByName("M")
	made := reflect.MakeMap(reflect.TypeOf(m))
	fmt.Println(entry.Type == reflect.TypeOf(m), made.Type() == entry.Type, reflect.DeepEqual(made.Interface(), m), entry.Type.Elem().Elem().Len())

	keys := map[[2]int]bool(nil)
	fmt.Println(reflect.TypeOf(&keys).Elem().Key().Len(), reflect.TypeOf(&keys).Elem() == reflect.TypeOf(keys))

	defer func() { fmt.Println(recover()) }()
	reflect.ValueOf(y).Index(3)
}

func main() {
	sites()
	kinds()
	types()
}
