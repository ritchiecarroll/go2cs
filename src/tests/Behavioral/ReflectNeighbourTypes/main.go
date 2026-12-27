// Issue 163: the slices, arrays and maps a library builds at run time from the type of a value it is given. No line of
// this program writes the type that reflect.SliceOf, ArrayOf or MapOf makes, so a Native AOT program has code for it only
// because the escape registry names it beside the type of the value (go2cs-gen, NeighbourTypes). Under the JIT every line
// matches Go in any case.
//
// Each group is the pattern of the library it names, and each has element types of its own, so no group can use what
// another one made the compiler write.
package main

import (
	"cmp"
	"fmt"
	"os"
	"reflect"
	"slices"
)

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: recovered: %v\n", name, r)
		}
	}()
	f()
}

// arrayOf copies a slice into an array of its length: testify's ObjectsAreEqual helper, pgx and go-toml.
func arrayOf(list any) any {
	v := reflect.ValueOf(list)
	a := reflect.New(reflect.ArrayOf(v.Len(), v.Type().Elem())).Elem()
	for i := 0; i < v.Len(); i++ {
		a.Index(i).Set(v.Index(i))
	}
	return a.Interface()
}

type celsius float64

type reading struct {
	Place string
	Value celsius
}

// keyValue and label are the shape of OpenTelemetry's attribute.Set, whose map key is an array it builds.
type label string

type keyValue struct {
	Key   label
	Value int64
}

// sorted copies a slice or an array into a new slice, in order: go-cmp's SortSlices and mapstructure.
func sorted(list any, compare func(a, b reflect.Value) int) any {
	v := reflect.ValueOf(list)
	order := make([]int, v.Len())
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return compare(v.Index(a), v.Index(b)) })
	s := reflect.MakeSlice(reflect.SliceOf(v.Type().Elem()), v.Len(), v.Len())
	for i, from := range order {
		s.Index(i).Set(v.Index(from))
	}
	return s.Interface()
}

type rank uint8

// members lists a map in the order of its keys: encoding/json/v2's sorted output, two slices of the map's own types.
func members(m any) {
	v := reflect.ValueOf(m)
	n := v.Len()
	keys := reflect.MakeSlice(reflect.SliceOf(v.Type().Key()), n, n)
	vals := reflect.MakeSlice(reflect.SliceOf(v.Type().Elem()), n, n)
	for i, iter := 0, v.MapRange(); iter.Next(); i++ {
		keys.Index(i).SetIterKey(iter)
		vals.Index(i).SetIterValue(iter)
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(keys.Index(a).String(), keys.Index(b).String()) })
	for _, i := range order {
		fmt.Print(" ", keys.Index(i), "=", vals.Index(i))
	}
	fmt.Printf(" %T %T\n", keys.Interface(), vals.Interface())
}

type city string

type people struct{ Count int }

// repeated reports the first key that comes twice for a map: encoding/json/v2's check for duplicate names.
func repeated(m any, keys ...any) any {
	seen := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(m).Key(), reflect.TypeOf(struct{}{})))
	for _, key := range keys {
		k := reflect.ValueOf(key)
		if seen.MapIndex(k).IsValid() {
			return fmt.Sprintf("%v in %T", key, seen.Interface())
		}
		seen.SetMapIndex(k, reflect.ValueOf(struct{}{}))
	}
	return nil
}

// distinct counts the different elements of a slice, an array or a map: validator's unique.
func distinct(list any) string {
	v := reflect.ValueOf(list)
	set := reflect.MakeMap(reflect.MapOf(v.Type().Elem(), reflect.TypeOf(struct{}{})))
	if v.Kind() == reflect.Map {
		for iter := v.MapRange(); iter.Next(); {
			set.SetMapIndex(iter.Value(), reflect.ValueOf(struct{}{}))
		}
	} else {
		for i := 0; i < v.Len(); i++ {
			set.SetMapIndex(v.Index(i), reflect.ValueOf(struct{}{}))
		}
	}
	return fmt.Sprintf("%d of %d in %T", set.Len(), v.Len(), set.Interface())
}

type seat struct {
	Row  int
	Side string
}

type grade int8

type shelf string

type port uint16

type host struct{ Name string }

func main() {
	only := ""
	if len(os.Args) > 1 {
		only = os.Args[1]
	}
	group := func(name string, f func()) {
		if only == "" || only == name {
			run(name, f)
		}
	}

	group("1 array of a slice", func() {
		fmt.Printf("1a %v %[1]T\n", arrayOf([]celsius{1.5, 2.5}))
		fmt.Printf("1b %v %[1]T\n", arrayOf([]reading{{"Oslo", 3}}))
		fmt.Println("1c", arrayOf([]celsius{4}) == arrayOf([]celsius{4}))
	})
	group("2 array as a map key", func() {
		sets := map[any]int{}
		sets[arrayOf([]keyValue{{"a", 1}, {"b", 2}})]++
		sets[arrayOf([]keyValue{{"a", 1}, {"b", 2}})]++
		sets[arrayOf([]keyValue{{"a", 1}})]++
		fmt.Println("2", len(sets), sets[arrayOf([]keyValue{{"a", 1}, {"b", 2}})])
	})
	group("3 slice of an array", func() {
		byValue := func(a, b reflect.Value) int { return cmp.Compare(a.Uint(), b.Uint()) }
		fmt.Printf("3 %v %[1]T\n", sorted([4]rank{9, 2, 7, 4}, byValue))
	})
	group("4 slices of a map", func() {
		fmt.Print("4")
		members(map[city]people{"Rome": {3}, "Bonn": {1}, "Lima": {2}})
	})
	group("5 set of a map's keys", func() {
		fmt.Println("5a", repeated(map[port]string{}, port(80), port(443), port(80)))
		fmt.Println("5b", repeated(map[host]bool{}, host{"a"}, host{"b"}, host{"a"}))
		h := &host{"c"}
		fmt.Println("5c", repeated(map[*host]bool{}, h, &host{"c"}) == nil)
	})
	group("6 set of the elements", func() {
		fmt.Println("6a", distinct([]seat{{1, "a"}, {1, "b"}, {1, "a"}}))
		fmt.Println("6b", distinct([3]grade{5, 5, 5}))
		fmt.Println("6c", distinct(map[string]shelf{"x": "top", "y": "low", "z": "top"}))
	})
}
