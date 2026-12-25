package main

import (
	"fmt"
	"go/token"
	"go/types"
)

type obj struct {
	types.Object
	n int
}

func (o *obj) Name() string { return "obj_" + o.Object.Name() }

type outer struct{ obj }

func main() {
	v := types.NewVar(token.NoPos, nil, "v", types.Typ[types.Int])
	var o types.Object = &obj{v, 1}
	fmt.Println(o.Name(), o.Type())
	o = &outer{obj{v, 2}}
	fmt.Println(o.Name(), o.Exported())
}
