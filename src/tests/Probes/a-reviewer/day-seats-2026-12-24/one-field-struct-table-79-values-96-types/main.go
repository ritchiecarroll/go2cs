// What reflect takes for what: every value against every type, through Convert, Set, Append, SetMapIndex as a value and
// as a key, a slice element, an array element, a struct field, a call's argument and a channel send.
package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"sync/atomic"
	"time"

	"pg3/lib"
)

type count int
type count2 count
type counts []int
type counts2 counts
type bytesT []byte
type dict map[string]int
type fn func() int
type ch chan int
type str string
type flt float64
type flag bool
type ptr *oneInt
type arr [2]int
type arr2 arr
type G[T any] []T
type GM[K comparable, V any] map[K]V
type oneOf[T any] struct{ V T }

type oneInt struct{ N int }
type oneIntAgain struct{ N int }
type overOneInt oneInt
type over2 overOneInt
type oneSlice struct{ S []int }
type oneMap struct{ M map[string]int }
type oneAny struct{ I any }
type oneString struct{ s string }
type oneEmbedded struct{ oneInt }
type oneEmbPtr struct{ *oneInt }
type oneEmbIface struct{ error }
type oneCount struct{ C count }
type oneCounts struct{ C counts }
type oneFunc struct{ F func() int }
type oneIface struct{ S fmt.Stringer }
type onePtr struct{ P *int }
type oneArray struct{ A [2]int }
type oneChan struct{ C chan int }
type oneNested struct{ O oneEmbedded }
type oneUnexp struct{ n int }
type twoInts struct{ A, B int }
type myErr struct{ code int }

func (e myErr) Error() string  { return "myErr" }
func (c count) String() string { return "count" }

func seven() int { return 7 }

func text(v reflect.Value, depth int) string {
	if !v.IsValid() {
		return "invalid"
	}
	if depth > 5 {
		return "..."
	}
	switch v.Kind() {
	case reflect.Bool:
		return fmt.Sprint(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprint(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return fmt.Sprint(v.Uint())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprint(v.Float())
	case reflect.String:
		return strconv.Quote(v.String())
	case reflect.Func:
		if v.IsNil() {
			return "func(nil)"
		}
		return "func"
	case reflect.Chan:
		if v.IsNil() {
			return "chan(nil)"
		}
		return "chan"
	case reflect.Pointer:
		if v.IsNil() {
			return "ptr(nil)"
		}
		return "&" + text(v.Elem(), depth+1)
	case reflect.Interface:
		if v.IsNil() {
			return "iface(nil)"
		}
		return "i[" + v.Elem().Type().String() + "]" + text(v.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return "slice(nil)"
		}
		out := "["
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				out += " "
			}
			out += text(v.Index(i), depth+1)
		}
		return out + "]"
	case reflect.Map:
		if v.IsNil() {
			return "map(nil)"
		}
		var parts []string
		it := v.MapRange()
		for it.Next() {
			parts = append(parts, text(it.Key(), depth+1)+":"+text(it.Value(), depth+1))
		}
		for i := 1; i < len(parts); i++ {
			for j := i; j > 0 && parts[j] < parts[j-1]; j-- {
				parts[j], parts[j-1] = parts[j-1], parts[j]
			}
		}
		out := "map["
		for i, p := range parts {
			if i > 0 {
				out += " "
			}
			out += p
		}
		return out + "]"
	case reflect.Struct:
		out := "{"
		for i := 0; i < v.NumField(); i++ {
			if i > 0 {
				out += " "
			}
			out += v.Type().Field(i).Name + ":" + text(v.Field(i), depth+1)
		}
		return out + "}"
	}
	return "kind " + v.Kind().String()
}

func show(v reflect.Value) string {
	if !v.IsValid() {
		return "invalid"
	}
	return v.Type().String() + " " + text(v, 0)
}

func try(f func() reflect.Value) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "PANIC " + fmt.Sprint(r)
		}
	}()
	return show(f())
}

func samples() []any {
	one := &oneInt{1}
	n := 9
	var st fmt.Stringer = count(1)
	c := make(chan int, 1)
	return []any{
		7, int64(7), uint8(7), 2.5, "s", true, []int{1}, []byte("ab"), map[string]int{"a": 1}, seven, c, one, [2]int{1, 2},
		errors.New("e"), []string{"a"}, [4]byte{1, 2, 3, 4}, func(int) int { return 1 },
		count(3), count2(3), counts{4}, counts2{4}, bytesT("x"), dict{"a": 1}, fn(seven), ch(c), str("s"), flt(2.5), flag(true),
		ptr(one), arr{1, 2}, arr2{1, 2}, G[int]{1}, G[count]{1}, GM[string, int]{"a": 1},
		oneOf[int]{1}, oneOf[[]int]{[]int{1}}, oneOf[count]{1}, oneOf[oneInt]{oneInt{1}},
		oneInt{5}, oneIntAgain{5}, overOneInt{5}, over2{5}, struct{ N int }{6}, struct{ S []int }{[]int{6}},
		oneSlice{[]int{1}}, oneMap{map[string]int{"a": 1}}, oneAny{1}, oneString{"s"}, oneEmbedded{oneInt{1}}, oneEmbPtr{one},
		oneEmbIface{errors.New("e")}, oneCount{1}, oneCounts{counts{1}}, oneFunc{seven}, oneIface{st}, onePtr{&n}, oneArray{[2]int{1, 2}},
		oneChan{c}, oneNested{oneEmbedded{oneInt{1}}}, oneUnexp{1}, twoInts{1, 2}, struct{}{}, myErr{1}, &myErr{2},
		lib.Count(1), lib.Names{"a"}, lib.One{N: 1}, lib.NewHidden(3), lib.Over{N: 1}, lib.Wrap[int]{V: 1}, lib.Wrap[[]int]{V: []int{1}},
		lib.Box[int]{1}, lib.ID{1, 2, 3, 4}, lib.Fn(func(int) int { return 1 }), lib.Err{Code: 1},
		time.Duration(5), time.Month(2), time.Time{}, os.FileMode(0644),
	}
}

func extraTypes() []reflect.Type {
	return []reflect.Type{
		reflect.TypeFor[any](), reflect.TypeFor[fmt.Stringer](), reflect.TypeFor[error](), reflect.TypeFor[*count](),
		reflect.TypeFor[[]oneInt](), reflect.TypeFor[map[string]oneInt](), reflect.TypeFor[[1]oneInt](), reflect.TypeFor[chan oneInt](),
		reflect.TypeFor[func(oneInt) oneInt](), reflect.TypeFor[*oneEmbedded](), reflect.TypeFor[atomic.Value](),
		reflect.TypeFor[atomic.Int32](), reflect.TypeFor[atomic.Bool](), reflect.TypeFor[atomic.Pointer[int]](),
		reflect.TypeFor[*time.Location](), reflect.TypeFor[oneOf[any]](), reflect.TypeFor[oneOf[*int]](),
	}
}

var str1 = reflect.ValueOf("k")
var one1 = reflect.ValueOf(1)

func row(way string, v reflect.Value, t reflect.Type) string {
	out := way + " " + v.Type().String() + " -> " + t.String()
	out += " | conv " + fmt.Sprint(v.CanConvert(t)) + " " + try(func() reflect.Value { return v.Convert(t) })
	out += " | asg " + fmt.Sprint(v.Type().AssignableTo(t), v.Type().ConvertibleTo(t), t.ConvertibleTo(v.Type()))
	out += " | set " + try(func() reflect.Value {
		slot := reflect.New(t).Elem()
		slot.Set(v)
		return slot
	})
	out += " | append " + try(func() reflect.Value { return reflect.Append(reflect.Zero(reflect.SliceOf(t)), v) })
	out += " | mapval " + try(func() reflect.Value {
		m := reflect.MakeMap(reflect.MapOf(str1.Type(), t))
		m.SetMapIndex(str1, v)
		return m
	})
	if t.Comparable() {
		out += " | mapkey " + try(func() reflect.Value {
			m := reflect.MakeMap(reflect.MapOf(t, one1.Type()))
			m.SetMapIndex(v, one1)
			return m
		})
	}
	out += " | index " + try(func() reflect.Value {
		s := reflect.MakeSlice(reflect.SliceOf(t), 1, 1)
		s.Index(0).Set(v)
		return s
	})
	out += " | array " + try(func() reflect.Value {
		a := reflect.New(reflect.ArrayOf(1, t)).Elem()
		a.Index(0).Set(v)
		return a
	})
	out += " | field " + try(func() reflect.Value {
		s := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "F", Type: t}})).Elem()
		s.Field(0).Set(v)
		return s.Field(0)
	})
	out += " | call " + try(func() reflect.Value {
		f := reflect.MakeFunc(reflect.FuncOf([]reflect.Type{t}, []reflect.Type{t}, false), func(a []reflect.Value) []reflect.Value { return a })
		return f.Call([]reflect.Value{v})[0]
	})
	out += " | send " + try(func() reflect.Value {
		c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1)
		c.Send(v)
		r, _ := c.Recv()
		return r
	})
	return out
}

func main() {
	all := samples()
	var types []reflect.Type
	seen := map[reflect.Type]bool{}
	for _, s := range all {
		if t := reflect.TypeOf(s); !seen[t] {
			seen[t] = true
			types = append(types, t)
		}
	}
	types = append(types, extraTypes()...)
	from, to := 0, len(all)
	if s := os.Getenv("PG_FROM"); s != "" {
		from, _ = strconv.Atoi(s)
	}
	if s := os.Getenv("PG_TO"); s != "" {
		to, _ = strconv.Atoi(s)
	}
	fmt.Println("values", len(all), "types", len(types))
	for i := from; i < to && i < len(all); i++ {
		v := reflect.ValueOf(all[i])
		slot := reflect.New(v.Type()).Elem()
		slot.Set(v)
		for _, t := range types {
			fmt.Println(strconv.Itoa(i) + " " + row("value", v, t))
			fmt.Println(strconv.Itoa(i) + " " + row("variable", slot, t))
		}
	}
	fmt.Println("done")
}
