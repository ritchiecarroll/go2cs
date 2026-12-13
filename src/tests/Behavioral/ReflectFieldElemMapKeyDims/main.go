// ReflectFieldElemMapKeyDims: a struct FIELD whose slice, array or channel element (at any depth, through
// pointers too) is a map with an array key carries that key's length. go2cs spells every [N]E as one array<E>,
// so the length has to ride the field's own record; read through the type and through a value, Key().Len()
// must answer Go's length.
package main

import (
	"fmt"
	"reflect"
)

type PF struct {
	M map[[3]int]bool
	F []map[[2]int]bool
	A [2]map[[4]int]bool
	N [][]map[[5]int]bool
	P *[]map[[6]int]bool
	C chan map[[7]int]bool
	Q [][2][3]map[[2][5]int]string
	// Controls: a field that is a map keeps its own key (an inner map in its value is the known second level),
	// and a named key carries its own length.
	V map[string][]map[[8]int]bool
	K []map[pair]bool
}

type pair [9]int

func l(t reflect.Type) (s string) {
	defer func() {
		if recover() != nil {
			s = "PANIC"
		}
	}()
	return fmt.Sprint(t.Len())
}

// key walks t's element chain to the first map and returns its key type.
func key(t reflect.Type) reflect.Type {
	for t.Kind() != reflect.Map {
		t = t.Elem()
	}
	return t.Key()
}

func main() {
	byType := reflect.TypeFor[PF]()
	byValue := reflect.ValueOf(PF{F: []map[[2]int]bool{{{1, 2}: true}}})
	for i := 0; i < byType.NumField(); i++ {
		f := byType.Field(i)
		if f.Name == "V" {
			continue
		}
		k := key(f.Type)
		vk := key(byValue.Field(i).Type())
		fmt.Println(f.Name, f.Type, "key", l(k), l(vk), k.String(), f.Type == byValue.Field(i).Type())
	}
	v := byType.Field(7).Type
	fmt.Println("V key", v.Key())
	fmt.Println("Q key dims", l(key(byType.Field(6).Type)), l(key(byType.Field(6).Type).Elem()))
	identity()
}

func try(f func() string) (s string) {
	defer func() {
		if recover() != nil {
			s = "PANIC"
		}
	}()
	return f()
}

// grown: a slice append regrew past its capacity, whose first map is nil and second is made. The new storage
// carries no creation record, so the made map answers.
func grown() []map[[2]int]bool {
	s := []map[[2]int]bool{}
	return append(s, nil, map[[2]int]bool{})
}

// identity: a field's type is the same type a value of it has, and a value of it assigns to the field. A nil slice,
// an array of nil maps, a nil map and a grown slice of nil maps carry no key length (the KnownIssues entry), so they
// are not here.
func identity() {
	ft := reflect.TypeFor[PF]()
	cases := []struct {
		name string
		i    int
		v    any
	}{
		{"M lit", 0, map[[3]int]bool{{1, 2, 3}: true}},
		{"F empty", 1, []map[[2]int]bool{}},
		{"F lit", 1, []map[[2]int]bool{{{1, 2}: true}}},
		{"F make", 1, make([]map[[2]int]bool, 2)},
		{"F grown", 1, grown()},
		{"A lit", 2, [2]map[[4]int]bool{{{1, 2, 3, 4}: true}}},
		{"A second", 2, [2]map[[4]int]bool{nil, {{1, 2, 3, 4}: true}}},
		{"N lit", 3, [][]map[[5]int]bool{{{{5}: true}}}},
		{"P empty", 4, &[]map[[6]int]bool{}},
		{"P lit", 4, &[]map[[6]int]bool{{{6}: true}}},
		{"C make", 5, make(chan map[[7]int]bool)},
		{"Q empty", 6, [][2][3]map[[2][5]int]string{}},
	}
	for _, c := range cases {
		t := reflect.TypeOf(c.v)
		fmt.Println(c.name, t, ft.Field(c.i).Type == t, try(func() string {
			var pf PF
			reflect.ValueOf(&pf).Elem().Field(c.i).Set(reflect.ValueOf(c.v))
			return "set"
		}))
	}
	// reflect's constructors keep the key length: the Value's type, and the made value's own.
	m, f, c := ft.Field(0).Type, ft.Field(1).Type, ft.Field(5).Type
	fmt.Println("Zero", reflect.Zero(m).Type() == m, reflect.Zero(f).Type() == f, reflect.Zero(c).Type() == c)
	fmt.Println("New", reflect.New(f).Elem().Type() == f, reflect.New(f).Type() == reflect.PointerTo(f))
	fmt.Println("MakeSlice", reflect.MakeSlice(f, 0, 0).Type() == f, reflect.TypeOf(reflect.MakeSlice(f, 0, 4).Interface()) == f)
	fmt.Println("MakeMap", reflect.MakeMap(m).Type() == m, reflect.TypeOf(reflect.MakeMap(m).Interface()) == m)
	fmt.Println("MakeChan", reflect.MakeChan(c, 1).Type() == c, reflect.TypeOf(reflect.MakeChan(c, 1).Interface()) == c)
}
