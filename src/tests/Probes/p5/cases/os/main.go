package main

import (
	"fmt"

	"github.com/robertkrimen/otto"
	"go.starlark.net/starlark"
)

func main() {
	vm := otto.New()
	v, err := vm.Run("1+2")
	fmt.Println(v, err)
	t := &starlark.Thread{Name: "t"}
	g, err := starlark.ExecFile(t, "a.star", "x = 1 + 2\ny = sorted([3,1,2])\n", nil)
	fmt.Println(g["x"], g["y"], err)
}
