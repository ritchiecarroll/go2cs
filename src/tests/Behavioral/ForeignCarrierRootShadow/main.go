// A struct field typed by ANOTHER package's interface-alias type (hooklib.Hook) records
// that type's descriptor carrier, rooted at the go namespace. The go/carriershadow import
// puts a go.go namespace in the closure, which captures a bare leading "go", so the
// carrier must be spelled global::-rooted (spf13/viper's decodeHook field, typed by
// go-viper/mapstructure's DecodeHookFunc, beside go.yaml.in/yaml/v3).
package main

import (
	"fmt"

	"go/carriershadow"
	"ForeignCarrierRootShadow/hooklib"
)

type Config struct {
	hook hooklib.Hook
	name string
}

func main() {
	c := Config{hook: hooklib.Default(), name: "cfg"}
	fmt.Println(c.name, c.hook, carriershadow.Two())

	c.hook = 42
	fmt.Println(c.hook)
}
