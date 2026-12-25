package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
)

type Rec struct{ Rows [][2]int }

const doc = `[[1,2],[3,4]]`

func dec(x [][2]int) string {
	err := json.Unmarshal([]byte(doc), &x)
	return fmt.Sprint(x, err)
}

func show(id int, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%02d PANIC %v\n", id, e)
		}
	}()
	fmt.Printf("%02d %s\n", id, f())
}

func main() {
	show(1, func() string {
		x := [][2]int(nil)
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(2, func() string {
		var x [][2]int = nil
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(3, func() string {
		var x [][2]int
		x = nil
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(4, func() string {
		x := [][2]int{}
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(5, func() string {
		x := make([][2]int, 0)
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(6, func() string {
		x := [][2]int{{9, 9}}
		x = x[:0]
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(x, err)
	})
	show(7, func() string {
		r := Rec{Rows: [][2]int{{9, 9}}}
		r.Rows = nil
		err := json.Unmarshal([]byte(`{"Rows":`+doc+`}`), &r)
		return fmt.Sprint(r, err)
	})
	show(8, func() string {
		x := map[string][2]int(nil)
		err := json.Unmarshal([]byte(`{"k":[1,2]}`), &x)
		return fmt.Sprint(x, err)
	})
	show(9, func() string { return dec(nil) })
	show(10, func() string { return dec([][2]int{{7, 7}, {8, 8}, {9, 9}}) })
	show(11, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode([][2]int{{1, 2}})
		x := [][2]int(nil)
		derr := gob.NewDecoder(&buf).Decode(&x)
		return fmt.Sprint(x, err, derr)
	})
	show(12, func() string {
		var x map[int][][2]int
		err := json.Unmarshal([]byte(`{"1":[[1,2]]}`), &x)
		return fmt.Sprint(x, err, reflect.DeepEqual(x, map[int][][2]int{1: {{1, 2}}}))
	})
	show(13, func() string {
		x := []*[2]int(nil)
		err := json.Unmarshal([]byte(doc), &x)
		return fmt.Sprint(*x[0], *x[1], err)
	})
	show(14, func() string {
		x := [][2]int(nil)
		v := reflect.ValueOf(&x).Elem()
		v.Set(reflect.Append(v, reflect.ValueOf([2]int{5, 6})))
		v.Set(reflect.Append(v, reflect.Zero(v.Type().Elem())))
		return fmt.Sprint(x, v.Type())
	})
}
