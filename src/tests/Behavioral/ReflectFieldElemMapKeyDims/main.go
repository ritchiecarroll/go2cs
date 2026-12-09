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
}
