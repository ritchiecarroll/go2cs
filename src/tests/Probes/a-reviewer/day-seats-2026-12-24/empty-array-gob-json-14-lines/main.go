// A struct with empty arrays of defined array types through gob, json and a deep copy by reflect.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
)

type Pair [2]int

type Trio [3]int

type Hold struct {
	Pairs [0]Pair
	N     int
}

type Cargo struct {
	A [3][0]Pair
	B [0][2]int
	D *[0]Pair
	E [][0]Pair
	F map[string][0]Pair
	K [0][2]Pair
	O [1][0]Trio
	P [1]Pair
	H Hold
	S string
}

var ptr = regexp.MustCompile(`0x[0-9a-f]+`)

func show(n int, f0 func() string) {
	f := func() string { return ptr.ReplaceAllString(f0(), "PTR") }
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func full() Cargo {
	return Cargo{D: &[0]Pair{}, E: [][0]Pair{{}, {}}, F: map[string][0]Pair{"a": {}}, P: [1]Pair{{1, 2}}, H: Hold{N: 7}, S: "s"}
}

func gobRound[T any](in T) string {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		return "encode: " + err.Error()
	}
	n := buf.Len()
	var out T
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		return fmt.Sprint(n, " decode: ", err)
	}
	return fmt.Sprintf("%d %+v %v", n, out, reflect.DeepEqual(in, out))
}

func jsonRound[T any](in T) string {
	b, err := json.Marshal(in)
	if err != nil {
		return "marshal: " + err.Error()
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return string(b) + " unmarshal: " + err.Error()
	}
	return fmt.Sprintf("%s %+v %v", b, out, reflect.DeepEqual(in, out))
}

// clone copies a value field by field and element by element through reflect.
func clone(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			out.Field(i).Set(clone(v.Field(i)))
		}
	case reflect.Array:
		for i := range v.Len() {
			out.Index(i).Set(clone(v.Index(i)))
		}
	case reflect.Slice:
		if !v.IsNil() {
			out.Set(reflect.MakeSlice(v.Type(), v.Len(), v.Len()))
			for i := range v.Len() {
				out.Index(i).Set(clone(v.Index(i)))
			}
		}
	case reflect.Pointer:
		if !v.IsNil() {
			out.Set(reflect.New(v.Type().Elem()))
			out.Elem().Set(clone(v.Elem()))
		}
	case reflect.Map:
		if !v.IsNil() {
			out.Set(reflect.MakeMap(v.Type()))
			for _, k := range v.MapKeys() {
				out.SetMapIndex(k, clone(v.MapIndex(k)))
			}
		}
	default:
		out.Set(v)
	}
	return out
}

func main() {
	show(1, func() string { return gobRound(Hold{N: 3}) })
	show(2, func() string { return gobRound(Cargo{}) })
	show(3, func() string { return gobRound(full()) })
	show(4, func() string { return gobRound([0]Pair{}) })
	show(5, func() string { return gobRound([3][0]Pair{}) })
	show(6, func() string { return gobRound(map[string][0]Pair{"k": {}}) })
	show(7, func() string { return gobRound([]any{}) + gobRound([][0]Trio{{}}) })
	show(8, func() string { return jsonRound(Hold{N: 3}) })
	show(9, func() string { return jsonRound(Cargo{}) })
	show(10, func() string { return jsonRound(full()) })
	show(11, func() string { return jsonRound([0]Pair{}) + jsonRound([3][0]Pair{}) + jsonRound(&[0]Pair{}) })
	show(12, func() string {
		var h Hold
		err := json.Unmarshal([]byte(`{"Pairs":[[1,2],[3,4]],"N":5}`), &h)
		var c Cargo
		err2 := json.Unmarshal([]byte(`{"A":[[],[[1,2]],[]],"K":[[[1,2],[3,4]]],"P":[[5,6]],"O":[[[1,2,3]]]}`), &c)
		return fmt.Sprintf("%+v %v %+v %v", h, err, c, err2)
	})
	show(13, func() string {
		in := full()
		out := clone(reflect.ValueOf(in)).Interface().(Cargo)
		return fmt.Sprintf("%+v %v %T %T", out, reflect.DeepEqual(in, out), out.A, out.H.Pairs)
	})
	show(14, func() string {
		gob.Register([0]Pair{})
		gob.Register([0]Trio{})
		return gobRound([]any{[0]Pair{}, [0]Trio{}, 1}) + gobRound(map[string]any{"p": [0]Pair{}})
	})
}
