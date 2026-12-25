package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
)

type J struct{ N int }

func nilConv() map[int][][2]int { return map[int][][2]int(nil) }
func nilPlain() map[int][][2]int { return nil }
func nilSlice() [][2]int        { return [][2]int(nil) }
func nilJ() map[int][][2]J      { return map[int][][2]J(nil) }
func fullJ() map[int][][2]J     { return map[int][][2]J{1: {{}}} }

const good = `{"1":[[1,2],[3,4]]}`
const bad = `{"1":[["a","b"],["c","d"]]}`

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
		x := map[int][][2]int(nil)
		err := json.Unmarshal([]byte(good), &x)
		return fmt.Sprint(x, err)
	})
	show(2, func() string {
		x := nilConv()
		err := json.Unmarshal([]byte(good), &x)
		return fmt.Sprint(x, err)
	})
	show(3, func() string {
		x := nilPlain()
		err := json.Unmarshal([]byte(good), &x)
		return fmt.Sprint(x, err)
	})
	show(4, func() string {
		x := nilSlice()
		err := json.Unmarshal([]byte(`[[1,2]]`), &x)
		return fmt.Sprint(x, err)
	})
	show(5, func() string {
		var x map[int][][2]J
		err := json.Unmarshal([]byte(bad), &x)
		return fmt.Sprint(x, err)
	})
	show(6, func() string {
		x := nilJ()
		err := json.Unmarshal([]byte(bad), &x)
		return fmt.Sprint(x, err)
	})
	show(7, func() string {
		x := nilJ()
		err := json.Unmarshal([]byte(`{"1":[[{"N":1},{"N":2}]]}`), &x)
		return fmt.Sprint(x, err)
	})
	show(8, func() string {
		x := nilConv()
		err := json.Unmarshal([]byte(`{"1":[[],[5]]}`), &x)
		return fmt.Sprint(x, err)
	})
	show(9, func() string {
		x := nilSlice()
		err := json.Unmarshal([]byte(`[[],null]`), &x)
		return fmt.Sprint(x, err)
	})
	show(10, func() string {
		x := fullJ()
		err := json.Unmarshal([]byte(bad), &x)
		return fmt.Sprint(x, err)
	})
	show(11, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(fullJ())
		x := nilJ()
		derr := gob.NewDecoder(&buf).Decode(&x)
		return fmt.Sprint(x, err, derr, reflect.DeepEqual(x, fullJ()))
	})
	show(12, func() string {
		a, b := fullJ(), fullJ()
		return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual([][2]J{{}}, [][2]J{{}}), reflect.DeepEqual(map[int][2]J{1: {}}, map[int][2]J{1: {}}))
	})
	show(13, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode([][2]J{{}, {{1}}})
		var x [][2]J
		derr := gob.NewDecoder(&buf).Decode(&x)
		return fmt.Sprint(x, err, derr, reflect.DeepEqual(x, [][2]J{{}, {{1}}}))
	})
	show(14, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(map[int][2]J{1: {}})
		var x map[int][2]J
		derr := gob.NewDecoder(&buf).Decode(&x)
		return fmt.Sprint(x, err, derr, reflect.DeepEqual(x, map[int][2]J{1: {}}))
	})
	show(15, func() string {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(map[int][][2]int{1: {{0, 0}}})
		var x map[int][][2]int
		derr := gob.NewDecoder(&buf).Decode(&x)
		return fmt.Sprint(x, err, derr, reflect.DeepEqual(x, map[int][][2]int{1: {{0, 0}}}), len(x[1][0]))
	})
}
