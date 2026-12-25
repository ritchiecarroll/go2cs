package main

import (
	"fmt"

	"x3/a/util"
	butil "x3/b/util"
	"x3/errors"
	mypkg "x3/my-pkg"
	"x3/object"
	"x3/system"
	"x3/types"
	"x3/user"
)

type utilT = util.T

func main() {
	u := user.New("x")
	u.Rename("y")
	var u2 user.User = *u
	u2.Rename("z")
	fmt.Println(u.Name(), u2.Name(), user.All().Len(), len(user.All()), user.Default.Name(), *u == u2)
	fmt.Println(util.Name, butil.Name, util.F(1), butil.F(1), butil.T{T: utilT{1}, W: 2}, butil.T{T: util.T{V: 3}}.V)
	c := system.Console{}
	system.Action(func() { c.WriteLine("hi") })
	fmt.Println(c.Lines, system.String("s"), system.Object{Type: "t"}, system.Int32)
	fmt.Println(mypkg.Stop, mypkg.Hook, mypkg.Action(0), object.New().Object(), object.New())
	e := errors.New("q")
	fmt.Printf("%q %v\n", e, errors.Is(e))
	id := types.Func(func(t types.Type) types.Type { return types.Typ[t.Kind()+1] })
	fmt.Println(id.Apply(types.Typ[types.Int]).Kind() == types.String, types.Typ[0] == nil, len(types.Typ))
	switch t := types.Typ[1]; t.Kind() {
	case types.Int:
		fmt.Printf("%T %v\n", t, t)
	}
	fmt.Printf("%T %T %T %T %T\n", u, user.All(), butil.T{}, mypkg.Start, id)
	util := util.T{V: 9}
	fmt.Println(util.V)
}
