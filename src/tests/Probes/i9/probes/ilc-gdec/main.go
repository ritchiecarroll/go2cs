package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type T0 struct {
	ID0 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T1 struct {
	ID1 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T2 struct {
	ID2 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T3 struct {
	ID3 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T4 struct {
	ID4 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T5 struct {
	ID5 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T6 struct {
	ID6 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T7 struct {
	ID7 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T8 struct {
	ID8 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T9 struct {
	ID9 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T10 struct {
	ID10 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T11 struct {
	ID11 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

type T12 struct {
	ID12 int `json:"id"`
	Name string `json:"name"`
	Tags []string `json:"tags"`
}

func list[T any](s string) ([]T, error) {
	var out []T
	err := json.Unmarshal([]byte(s), &out)
	return out, err
}

func table[T any](s string) (map[string]T, error) {
	out := map[string]T{}
	err := json.NewDecoder(strings.NewReader(s)).Decode(&out)
	return out, err
}

func show[T any](v T, err error) { fmt.Printf("%+v %v\n", v, err) }

func main() {
	show(list[T0](`[{"id":0,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T0](`{"k":{"id":0,"name":"b"}}`))
	show(list[T1](`[{"id":1,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T1](`{"k":{"id":1,"name":"b"}}`))
	show(list[T2](`[{"id":2,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T2](`{"k":{"id":2,"name":"b"}}`))
	show(list[T3](`[{"id":3,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T3](`{"k":{"id":3,"name":"b"}}`))
	show(list[T4](`[{"id":4,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T4](`{"k":{"id":4,"name":"b"}}`))
	show(list[T5](`[{"id":5,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T5](`{"k":{"id":5,"name":"b"}}`))
	show(list[T6](`[{"id":6,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T6](`{"k":{"id":6,"name":"b"}}`))
	show(list[T7](`[{"id":7,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T7](`{"k":{"id":7,"name":"b"}}`))
	show(list[T8](`[{"id":8,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T8](`{"k":{"id":8,"name":"b"}}`))
	show(list[T9](`[{"id":9,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T9](`{"k":{"id":9,"name":"b"}}`))
	show(list[T10](`[{"id":10,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T10](`{"k":{"id":10,"name":"b"}}`))
	show(list[T11](`[{"id":11,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T11](`{"k":{"id":11,"name":"b"}}`))
	show(list[T12](`[{"id":12,"name":"a","tags":["x"]},{"id":2}]`))
	show(table[T12](`{"k":{"id":12,"name":"b"}}`))
}
