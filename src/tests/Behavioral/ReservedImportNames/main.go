package main

import (
	"fmt"

	"ReservedImportNames/any"
	"ReservedImportNames/array"
	renamed "ReservedImportNames/slice"
)

// A package can have a name that the emitted C# needs for itself. Every interface{} is written `any`, so an import
// of a package any took that name from the whole file; and `array` and `slice` are types of the runtime library.
// google.golang.org/genproto/googleapis/cloud/functions/v1beta2 is the real case of the first.

type message struct {
	Request *any.Any
	Value   interface{}
}

var goTypes = []interface{}{
	(*message)(nil),
	(*any.Any)(nil),
	"text",
}

var one interface{} = &any.Any{URL: "one"}

var byName = map[string]interface{}{"a": 1, "b": any.Any{URL: "u"}}

func describe(v interface{}) string {
	switch t := v.(type) {
	case fmt.Stringer:
		return t.String()
	case []interface{}:
		return fmt.Sprint("list of ", len(t))
	case nil:
		return "nil"
	}

	return fmt.Sprintf("%T", v)
}

type counter interface{ Count() int }

// The adapter of a type of such a package names the package as Go does: nats.go registers `&builtin.JsonEncoder{}`.
var counters = map[string]counter{"item": &array.Item{N: 10}}

func main() {
	fmt.Println(counters["item"].Count(), counters["item"].Count())

	for _, t := range goTypes {
		fmt.Printf("%T\n", t)
	}

	fmt.Println(one.(*any.Any).URL, byName["a"], byName["b"])
	fmt.Println(describe(one), describe(goTypes), describe(nil), describe(message{&any.Any{URL: "x"}, 1}))

	items := []array.Item{{N: 1}, {N: 2}}
	fixed := [2]*array.Item{array.New(3), &array.Item{N: 4}}
	fmt.Println(items, fixed[0].N, fixed[1].N, array.Item{N: 5})

	own(6)
	fmt.Println(renamed.New(7).N, &renamed.Item{N: 8})
}
