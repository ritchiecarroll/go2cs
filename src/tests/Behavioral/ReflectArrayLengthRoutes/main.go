// ReflectArrayLengthRoutes compares every way a program obtains the reflect.Type of one type whose Go name holds an
// array length: reflect.TypeFor, a typed nil pointer, a nil value, an empty value, a value in an `any`, a struct field and
// a pointer to a variable. Go names one type by all of them, so a map[reflect.Type] filled through one is read through
// any other.
//
// C# spells every Go [N]T as one array<T>, so each route has to carry the lengths, and all of them: a route that carries
// fewer names another type and says nothing. The types are every pair of a slice, an array, a pointer, a map (with a
// plain key, an array key and a key that points to an array) and a channel that holds a length, and some longer ones.
// An array OF slices, maps, pointers or channels is not here: its value does not carry the lengths below its own. Nor is a
// one-way channel under a map, or one of arrays behind the address of a variable: the direction is what is lost there.
package main

import (
	"fmt"
	"reflect"
)

func lengths(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), lengths(t.Elem()))
	case reflect.Pointer:
		return "*" + lengths(t.Elem())
	case reflect.Slice:
		return "[]" + lengths(t.Elem())
	case reflect.Chan:
		return t.ChanDir().String() + " " + lengths(t.Elem())
	case reflect.Map:
		return "map[" + lengths(t.Key()) + "]" + lengths(t.Elem())
	}
	return t.Name()
}

func show(name string, want reflect.Type, routes ...reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Print(name, " ", lengths(want))
	for _, t := range routes {
		fmt.Print(" ", t == want)
	}
	fmt.Println()
}

func part0() {
	{
		var v [2]bool
		var a any = v
		s := struct{ F [2]bool }{}
		show("[2]bool", reflect.TypeFor[[2]bool](), reflect.TypeOf((*[2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [3]bool
		var a any = v
		s := struct{ F [3]bool }{}
		show("[3]bool", reflect.TypeFor[[3]bool](), reflect.TypeOf((*[3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool]bool
		var a any = v
		s := struct{ F map[[4]bool]bool }{}
		show("map[[4]bool]bool", reflect.TypeFor[map[[4]bool]bool](), reflect.TypeOf((*map[[4]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool]bool
		var a any = v
		s := struct{ F map[*[5]bool]bool }{}
		show("map[*[5]bool]bool", reflect.TypeFor[map[*[5]bool]bool](), reflect.TypeOf((*map[*[5]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [][2]bool
		var a any = v
		s := struct{ F [][2]bool }{}
		show("[][2]bool", reflect.TypeFor[[][2]bool](), reflect.TypeOf((*[][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [][3]bool
		var a any = v
		s := struct{ F [][3]bool }{}
		show("[][3]bool", reflect.TypeFor[[][3]bool](), reflect.TypeOf((*[][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v []map[[4]bool]bool
		var a any = v
		s := struct{ F []map[[4]bool]bool }{}
		show("[]map[[4]bool]bool", reflect.TypeFor[[]map[[4]bool]bool](), reflect.TypeOf((*[]map[[4]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([]map[[4]bool]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v []map[*[5]bool]bool
		var a any = v
		s := struct{ F []map[*[5]bool]bool }{}
		show("[]map[*[5]bool]bool", reflect.TypeFor[[]map[*[5]bool]bool](), reflect.TypeOf((*[]map[*[5]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([]map[*[5]bool]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [2][2]bool
		var a any = v
		s := struct{ F [2][2]bool }{}
		show("[2][2]bool", reflect.TypeFor[[2][2]bool](), reflect.TypeOf((*[2][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([2][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [2][3]bool
		var a any = v
		s := struct{ F [2][3]bool }{}
		show("[2][3]bool", reflect.TypeFor[[2][3]bool](), reflect.TypeOf((*[2][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([2][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [3][2]bool
		var a any = v
		s := struct{ F [3][2]bool }{}
		show("[3][2]bool", reflect.TypeFor[[3][2]bool](), reflect.TypeOf((*[3][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([3][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [3][3]bool
		var a any = v
		s := struct{ F [3][3]bool }{}
		show("[3][3]bool", reflect.TypeFor[[3][3]bool](), reflect.TypeOf((*[3][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([3][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v *[2]bool
		var a any = v
		s := struct{ F *[2]bool }{}
		show("*[2]bool", reflect.TypeFor[*[2]bool](), reflect.TypeOf((**[2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(new([2]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v *[3]bool
		var a any = v
		s := struct{ F *[3]bool }{}
		show("*[3]bool", reflect.TypeFor[*[3]bool](), reflect.TypeOf((**[3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(new([3]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v *map[[4]bool]bool
		var a any = v
		s := struct{ F *map[[4]bool]bool }{}
		show("*map[[4]bool]bool", reflect.TypeFor[*map[[4]bool]bool](), reflect.TypeOf((**map[[4]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(new(map[[4]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v *map[*[5]bool]bool
		var a any = v
		s := struct{ F *map[*[5]bool]bool }{}
		show("*map[*[5]bool]bool", reflect.TypeFor[*map[*[5]bool]bool](), reflect.TypeOf((**map[*[5]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(new(map[*[5]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[string][2]bool
		var a any = v
		s := struct{ F map[string][2]bool }{}
		show("map[string][2]bool", reflect.TypeFor[map[string][2]bool](), reflect.TypeOf((*map[string][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[string][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[string][3]bool
		var a any = v
		s := struct{ F map[string][3]bool }{}
		show("map[string][3]bool", reflect.TypeFor[map[string][3]bool](), reflect.TypeOf((*map[string][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[string][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool][]bool
		var a any = v
		s := struct{ F map[[4]bool][]bool }{}
		show("map[[4]bool][]bool", reflect.TypeFor[map[[4]bool][]bool](), reflect.TypeOf((*map[[4]bool][]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool][]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool][2]bool
		var a any = v
		s := struct{ F map[[4]bool][2]bool }{}
		show("map[[4]bool][2]bool", reflect.TypeFor[map[[4]bool][2]bool](), reflect.TypeOf((*map[[4]bool][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
}

func part1() {
	{
		var v map[[4]bool][3]bool
		var a any = v
		s := struct{ F map[[4]bool][3]bool }{}
		show("map[[4]bool][3]bool", reflect.TypeFor[map[[4]bool][3]bool](), reflect.TypeOf((*map[[4]bool][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool]*bool
		var a any = v
		s := struct{ F map[[4]bool]*bool }{}
		show("map[[4]bool]*bool", reflect.TypeFor[map[[4]bool]*bool](), reflect.TypeOf((*map[[4]bool]*bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool]*bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool]map[string]bool
		var a any = v
		s := struct{ F map[[4]bool]map[string]bool }{}
		show("map[[4]bool]map[string]bool", reflect.TypeFor[map[[4]bool]map[string]bool](), reflect.TypeOf((*map[[4]bool]map[string]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool]map[string]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[4]bool]chan bool
		var a any = v
		s := struct{ F map[[4]bool]chan bool }{}
		show("map[[4]bool]chan bool", reflect.TypeFor[map[[4]bool]chan bool](), reflect.TypeOf((*map[[4]bool]chan bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[4]bool]chan bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}

	{
		var v map[*[5]bool][]bool
		var a any = v
		s := struct{ F map[*[5]bool][]bool }{}
		show("map[*[5]bool][]bool", reflect.TypeFor[map[*[5]bool][]bool](), reflect.TypeOf((*map[*[5]bool][]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool][]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool][2]bool
		var a any = v
		s := struct{ F map[*[5]bool][2]bool }{}
		show("map[*[5]bool][2]bool", reflect.TypeFor[map[*[5]bool][2]bool](), reflect.TypeOf((*map[*[5]bool][2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool][2]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool][3]bool
		var a any = v
		s := struct{ F map[*[5]bool][3]bool }{}
		show("map[*[5]bool][3]bool", reflect.TypeFor[map[*[5]bool][3]bool](), reflect.TypeOf((*map[*[5]bool][3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool][3]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool]*bool
		var a any = v
		s := struct{ F map[*[5]bool]*bool }{}
		show("map[*[5]bool]*bool", reflect.TypeFor[map[*[5]bool]*bool](), reflect.TypeOf((*map[*[5]bool]*bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool]*bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool]map[string]bool
		var a any = v
		s := struct{ F map[*[5]bool]map[string]bool }{}
		show("map[*[5]bool]map[string]bool", reflect.TypeFor[map[*[5]bool]map[string]bool](), reflect.TypeOf((*map[*[5]bool]map[string]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool]map[string]bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[*[5]bool]chan bool
		var a any = v
		s := struct{ F map[*[5]bool]chan bool }{}
		show("map[*[5]bool]chan bool", reflect.TypeFor[map[*[5]bool]chan bool](), reflect.TypeOf((*map[*[5]bool]chan bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[*[5]bool]chan bool{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}

	{
		var v chan [2]bool
		var a any = v
		s := struct{ F chan [2]bool }{}
		show("chan [2]bool", reflect.TypeFor[chan [2]bool](), reflect.TypeOf((*chan [2]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(chan [2]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v chan [3]bool
		var a any = v
		s := struct{ F chan [3]bool }{}
		show("chan [3]bool", reflect.TypeFor[chan [3]bool](), reflect.TypeOf((*chan [3]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(chan [3]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v chan map[[4]bool]bool
		var a any = v
		s := struct{ F chan map[[4]bool]bool }{}
		show("chan map[[4]bool]bool", reflect.TypeFor[chan map[[4]bool]bool](), reflect.TypeOf((*chan map[[4]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(chan map[[4]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v chan map[*[5]bool]bool
		var a any = v
		s := struct{ F chan map[*[5]bool]bool }{}
		show("chan map[*[5]bool]bool", reflect.TypeFor[chan map[*[5]bool]bool](), reflect.TypeOf((*chan map[*[5]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(chan map[*[5]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}

	{
		var v <-chan map[[4]bool]bool
		var a any = v
		s := struct{ F <-chan map[[4]bool]bool }{}
		show("<-chan map[[4]bool]bool", reflect.TypeFor[<-chan map[[4]bool]bool](), reflect.TypeOf((*<-chan map[[4]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(<-chan map[[4]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v <-chan map[*[5]bool]bool
		var a any = v
		s := struct{ F <-chan map[*[5]bool]bool }{}
		show("<-chan map[*[5]bool]bool", reflect.TypeFor[<-chan map[*[5]bool]bool](), reflect.TypeOf((*<-chan map[*[5]bool]bool)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(make(<-chan map[*[5]bool]bool)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
}

func part2() {
	{
		var v [][5][]map[[4]bool][5]*int64
		var a any = v
		s := struct{ F [][5][]map[[4]bool][5]*int64 }{}
		show("[][5][]map[[4]bool][5]*int64", reflect.TypeFor[[][5][]map[[4]bool][5]*int64](), reflect.TypeOf((*[][5][]map[[4]bool][5]*int64)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([][5][]map[[4]bool][5]*int64{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v [][5][][3]uint8
		var a any = v
		s := struct{ F [][5][][3]uint8 }{}
		show("[][5][][3]uint8", reflect.TypeFor[[][5][][3]uint8](), reflect.TypeOf((*[][5][][3]uint8)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([][5][][3]uint8{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v []chan map[[8]string]float64
		var a any = v
		s := struct{ F []chan map[[8]string]float64 }{}
		show("[]chan map[[8]string]float64", reflect.TypeFor[[]chan map[[8]string]float64](), reflect.TypeOf((*[]chan map[[8]string]float64)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([]chan map[[8]string]float64{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[string][][3]chan [2]int
		var a any = v
		s := struct{ F map[string][][3]chan [2]int }{}
		show("map[string][][3]chan [2]int", reflect.TypeFor[map[string][][3]chan [2]int](), reflect.TypeOf((*map[string][][3]chan [2]int)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[string][][3]chan [2]int{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v *[]*[2][3]string
		var a any = v
		s := struct{ F *[]*[2][3]string }{}
		show("*[]*[2][3]string", reflect.TypeFor[*[]*[2][3]string](), reflect.TypeOf((**[]*[2][3]string)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(new([]*[2][3]string)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}

	{
		var v []map[string][3][]int
		var a any = v
		s := struct{ F []map[string][3][]int }{}
		show("[]map[string][3][]int", reflect.TypeFor[[]map[string][3][]int](), reflect.TypeOf((*[]map[string][3][]int)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf([]map[string][3][]int{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
	{
		var v map[[2][3]int][4]string
		var a any = v
		s := struct{ F map[[2][3]int][4]string }{}
		show("map[[2][3]int][4]string", reflect.TypeFor[map[[2][3]int][4]string](), reflect.TypeOf((*map[[2][3]int][4]string)(nil)).Elem(), reflect.TypeOf(v), reflect.TypeOf(a),
			reflect.TypeOf(map[[2][3]int][4]string{}), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(&v).Elem())
	}
}

func main() {
	part0()
	part1()
	part2()
}
