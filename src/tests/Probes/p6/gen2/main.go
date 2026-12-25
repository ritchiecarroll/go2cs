package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"reflect"

	"gen2/lib"
)

func decode[T any](s string) (T, error) {
	var v T
	err := json.Unmarshal([]byte(s), &v)
	return v, err
}

type client[T any] struct{ body string }

func (c client[T]) get() (T, error) {
	var v T
	err := json.NewDecoder(bytes.NewBufferString(c.body)).Decode(&v)
	return v, err
}

func text[T any](v T, err error) string {
	b, e := json.Marshal(v)
	return fmt.Sprint(string(b), " ", err, " ", e)
}

func gobs[T any](v T) (T, error) {
	var b bytes.Buffer
	var w T
	if err := gob.NewEncoder(&b).Encode(v); err != nil {
		return w, err
	}
	err := gob.NewDecoder(&b).Decode(&w)
	return w, err
}

func xmls[T any](s string) (T, error) {
	var v T
	err := xml.Unmarshal([]byte(s), &v)
	return v, err
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

type X01 struct{ N int }
type T01 struct{ M map[string][]X01 }

type X02 struct{ N int }
type T02 map[string][]X02

type X03 struct{ N int }
type T03 []X03

type X04 struct{ N int }
type T04 struct{ S []X04 }

type X05 struct{ N int }
type T05 struct{ M map[string]X05 }

type X06 struct{ N int }
type T06 struct{ M map[string]*X06 }

type X07 struct{ N int }
type T07 struct{ M map[string][2]X07 }

type X08 struct{ N int }
type T08 struct{ M map[string]map[string]X08 }

type X09 struct{ N int }
type T09 struct{ S [][]X09 }

type X10 struct{ N int }
type T10 struct{ P *[]X10 }

type X11 struct{ N int }
type T11 struct{ P *map[string]X11 }

type X20 struct{ N int }
type T20 struct{ M map[string][]X20 }

type X21 struct{ N int }
type T21 struct{ M map[string][]X21 }

type X22 struct {
	N int `xml:"n"`
}
type T22 struct {
	S []X22  `xml:"s"`
	P *[]X22 `xml:"p"`
}

type X23 struct{ N int }
type T23 struct{ M map[string][]X23 }

type X24 struct{ N int }
type T24 struct{ M map[string][]X24 }

var _ any = T23{}

type L1 struct{ N int }
type L2 struct{ N int }
type L3 struct{ N int }
type L4 struct{ N int }
type L5 struct{ N int }
type L6 struct{ N int }
type L7 struct{ N int }

type reply struct {
	Code int
	Data any
}
type store struct{ held any }

func (s *store) put(v any) { s.held = v }

type R1 struct{ N int }
type R2 struct{ N int }
type R3 struct{ N int }

func main() {
	try("json struct with map of slices", func() string { return text(decode[T01](`{"M":{"a":[{"N":1}]}}`)) })
	try("json map of slices", func() string { return text(decode[T02](`{"a":[{"N":1}]}`)) })
	try("json slice", func() string { return text(decode[T03](`[{"N":1}]`)) })
	try("json struct with slice", func() string { return text(decode[T04](`{"S":[{"N":1}]}`)) })
	try("json struct with map", func() string { return text(decode[T05](`{"M":{"a":{"N":1}}}`)) })
	try("json struct with map of pointers", func() string { return text(decode[T06](`{"M":{"a":{"N":1}}}`)) })
	try("json struct with map of arrays", func() string { return text(decode[T07](`{"M":{"a":[{"N":1},{"N":2}]}}`)) })
	try("json struct with map of maps", func() string { return text(decode[T08](`{"M":{"a":{"b":{"N":1}}}}`)) })
	try("json struct with slice of slices", func() string { return text(decode[T09](`{"S":[[{"N":1}]]}`)) })
	try("json struct with pointer to slice", func() string { return text(decode[T10](`{"P":[{"N":1}]}`)) })
	try("json struct with pointer to map", func() string { return text(decode[T11](`{"P":{"a":{"N":1}}}`)) })
	try("json generic client", func() string { return text(client[T20]{`{"M":{"a":[{"N":1}]}}`}.get()) })
	try("gob", func() string { return text(gobs(T21{map[string][]X21{"a": {{1}}}})) })
	try("xml", func() string { return text(xmls[T22](`<T22><s><n>1</n></s><s><n>2</n></s><p><n>3</n></p></T22>`)) })
	try("line json", func() string { return text(decode[T23](`{"M":{"a":[{"N":1}]}}`)) })
	try("not generic", func() string {
		var v T24
		err := json.Unmarshal([]byte(`{"M":{"a":[{"N":1}]}}`), &v)
		return text(v, err)
	})
	g := `{"a":[{"N":1}]}`
	try("lib decode of T", func() string { return text(lib.Decode[map[string][]L1](g)) })
	try("lib map of T", func() string { return text(lib.DecodeMap[L2](`{"a":{"N":1}}`)) })
	try("lib map of slices of T, result printed", func() string { return text(lib.DecodeGroups[L3](g)) })
	try("lib map of T with T a slice", func() string { return text(lib.DecodeMap[[]L4](g)) })
	try("lib struct over T", func() string { return text(lib.DecodePage[L5](`{"Items":` + g + `,"Next":[{"N":2}]}`)) })
	try("lib reflect.New of []T", func() string { return fmt.Sprint(lib.NewSlice[L6]()) })
	try("lib map of slices of T, kept inside", func() string { return fmt.Sprint(lib.CountGroups[L7](g)) })
	try("literal field", func() string {
		return fmt.Sprint(reflect.New(reflect.TypeOf(reply{1, []R1{{1}}}.Data)).Elem().Len())
	})
	try("literal field map", func() string {
		return fmt.Sprint(reflect.New(reflect.TypeOf(reply{1, map[string]R2{"a": {1}}}.Data)).Elem().Len())
	})
	try("pointer method", func() string {
		s := &store{}
		s.put([]R3{{1}})
		return fmt.Sprint(reflect.New(reflect.TypeOf(s.held)).Elem().Len())
	})
}
