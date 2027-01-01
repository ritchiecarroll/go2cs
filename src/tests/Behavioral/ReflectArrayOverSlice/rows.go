package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"
)

type packet struct {
	Kind int64
	Rows [4][2]float64
}

type row [2]int32
type grid [3]row

type board struct {
	Cube [2][3][2]int16
	Grid grid
	Pair [2]row
}

type owner struct {
	Name string
	B    board
}

// rows has reflect, and what is made with it, use the arrays of arrays of a struct that lies over a slice's elements, of one in
// a variable and of one beside a string: each element is the struct's own.
func rows() {
	f := make([]float64, 9)
	p := (*packet)(unsafe.Pointer(&f[0]))
	v := reflect.ValueOf(p).Elem().Field(1)
	fmt.Println(v.Type(), v.Len(), v.Index(3).Len(), v.CanSet(), v.IsZero())
	for i := range v.Len() {
		for j := range v.Index(i).Len() {
			v.Index(i).Index(j).SetFloat(float64(10*i + j))
		}
	}
	fmt.Println(f[1:], p.Rows[3][1])
	f[3] = 7
	fmt.Printf("%v %+v\n", v.Interface(), p)
	v.Index(0).Set(v.Index(3))
	q := v.Index(2).Index(1).Addr().Interface().(*float64)
	*q = 5
	r := v.Index(2).Addr().Interface().(*[2]float64)
	r[0] = 6
	fmt.Println(f[1:], q == &f[6], reflect.ValueOf(*p).Field(1).Index(2))
	fmt.Println(reflect.DeepEqual(p, &packet{Rows: [4][2]float64{{30, 31}, {7, 11}, {6, 5}, {30, 31}}}), v.Equal(v), v.Addr().Type(), v.Addr().Elem().Len())

	o := owner{Name: "o"}
	w := (*board)(unsafe.Pointer(&make([]int32, 16)[0]))
	for _, b := range []*board{w, new(board), &o.B} {
		e := reflect.ValueOf(b).Elem()
		n := int64(0)
		count(e, &n)
		old := e.Field(1).Interface()
		e.Field(1).Index(2).Index(0).SetZero()
		fmt.Println(*b, old, e.Field(1).Type(), e.Field(1).Index(1).Addr().Type(), e.Field(0).Index(1).Type())
		e.Field(0).Index(0).Set(e.Field(0).Index(1))
		e.Field(2).Set(reflect.ValueOf([2]row{{1, 2}, {3, 4}}))
		text, err := json.Marshal(b)
		fmt.Println(string(text), err)
		c := new(board)
		fmt.Println(json.Unmarshal(text, c), *c == *b, reflect.DeepEqual(b, c))
		e.Field(0).SetZero()
		fmt.Println(json.Unmarshal([]byte(`{"Grid":[[7,8],[9]],"Cube":[[[1]]]}`), b), *b)
	}
	fmt.Printf("%+v\n", o)
}

func count(v reflect.Value, n *int64) {
	if v.CanInt() {
		*n++
		v.SetInt(*n)
		return
	}
	if v.Kind() == reflect.Struct {
		for i := range v.NumField() {
			count(v.Field(i), n)
		}
		return
	}
	for i := range v.Len() {
		count(v.Index(i), n)
	}
}

// longer reads an array through a pointer to its first elements that was made into a longer one again. reflect is asked about the
// shorter pointer between the two.
func longer() {
	var a [8]int32
	for i := range a {
		a[i] = int32(i)
	}
	p := unsafe.Pointer(&a)
	fmt.Println(reflect.ValueOf((*[2]int32)(p)).Elem().Interface())
	fmt.Println(*(*[8]int32)(p), *(*[5]int32)(p))
	fmt.Println(reflect.ValueOf((*[2]int32)(p)).Elem().Interface())
	b := (*[8]int32)(p)
	b[7] = 70
	c := (*[1 << 20]int32)(p)[:8:8]
	c[6] = 60
	fmt.Println(a, len(b), len(c), unsafe.Slice((*int32)(p), 8))
}
