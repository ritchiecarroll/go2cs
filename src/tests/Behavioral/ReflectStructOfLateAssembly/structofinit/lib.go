// Package structofinit is the init-order half of the ReflectStructOfLateAssembly guard. Its init calls
// reflect.StructOf for the struct type that only package zinit declares. Go initializes packages in import-path order,
// so this init runs before zinit's: StructOf's search for the program's own type must not run zinit's init early.
package structofinit

import (
	"fmt"
	"reflect"
)

// Built is the type StructOf answered during this package's init.
var Built reflect.Type

func init() {
	Built = reflect.StructOf([]reflect.StructField{{Name: "ZField", Type: reflect.TypeOf(0)}})
	fmt.Println("structofinit init:", Built.String())
}
