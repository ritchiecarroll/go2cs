package main

import (
	"fmt"
	"reflect"
)

// A nil pointer to an array has no pointee to measure, so its length rides the value
// (NilBoxOfDims) or the boundary that boxes it into an interface. Each line below names one
// producer of such a nil, or one creation of a map whose key or value reaches an array.

type holder struct{ p *[2]int8 }

type grid [3][2]uint8

var pkgZero *[5]uint16
var pkgNil *[6]int = nil
var pkgNamed *grid

// show prints the type and its length; a length the runtime cannot answer prints as refused
// rather than ending the program, so every line reports on its own.
func show(label string, t reflect.Type) {
	defer func() {
		if recover() != nil {
			fmt.Println(label, t, "refused")
		}
	}()

	fmt.Println(label, t, t.Len())
}

func main() {
	// Producers that were already right: the local zero value, an assigned nil, a conversion.
	var local *[4]int32
	show("local zero:", reflect.TypeOf(local).Elem())
	var assigned *[3]int
	assigned = nil
	show("assigned nil:", reflect.TypeOf(assigned).Elem())
	show("conversion:", reflect.TypeOf((*[8]byte)(nil)).Elem())

	// A local declared `= nil`, and package-level variables.
	var localNil *[3]int = nil
	show("local = nil:", reflect.TypeOf(localNil).Elem())
	show("package zero:", reflect.TypeOf(pkgZero).Elem())
	show("package = nil:", reflect.TypeOf(pkgNil).Elem())
	show("package named:", reflect.TypeOf(pkgNamed).Elem())

	// Their addresses: the pointee is the nil pointer itself.
	show("&local = nil:", reflect.TypeOf(&localNil).Elem().Elem())
	show("&package zero:", reflect.TypeOf(&pkgZero).Elem().Elem())

	// Nils no declaration produces: a struct field, slice, array and map elements, a receive.
	var h holder
	show("struct field:", reflect.TypeOf(h.p).Elem())
	elems := []*[4]int{nil}
	show("slice element:", reflect.TypeOf(elems[0]).Elem())
	var arr [2]*[4]int
	show("array element:", reflect.TypeOf(arr[1]).Elem())
	byName := map[string]*[4]int{}
	show("map miss:", reflect.TypeOf(byName["x"]).Elem())
	ch := make(chan *[7]int, 1)
	ch <- nil
	show("receive:", reflect.TypeOf(<-ch).Elem())
	var boxed any = h.p
	fmt.Printf("%T %v\n", boxed, boxed == nil)

	// Maps whose value or key is an array, created empty: the length is the map's static type.
	values := map[string][4]int{}
	show("map literal value:", reflect.TypeOf(values).Elem())
	made := make(map[string][4]int)
	show("make value:", reflect.TypeOf(made).Elem())
	keys := make(map[[8]byte]bool)
	show("make key:", reflect.TypeOf(keys).Key())
	nested := map[string]map[int][2]float64{}
	show("nested value:", reflect.TypeOf(nested).Elem().Elem())
	fmt.Printf("%T %T\n", values, keys)
	values["a"] = [4]int{1, 2, 3, 4}
	delete(values, "a")
	show("emptied again:", reflect.TypeOf(values).Elem())
	full := map[string][2]rune{"x": {'a', 'b'}}
	show("map literal entries:", reflect.TypeOf(full).Elem())
}
