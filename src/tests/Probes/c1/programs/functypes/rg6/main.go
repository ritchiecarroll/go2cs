package main

import (
	"fmt"
	"reflect"
)

func sum(b []byte) [4]byte { return [4]byte{1} }

type Params struct{ Sum func([]byte) [4]byte }

func main() {
	field := reflect.TypeOf(Params{}).Field(0).Type
	providers := map[reflect.Type]string{reflect.TypeOf(sum): "sum"}
	fmt.Printf("%v %q\n", field, providers[field])
}
