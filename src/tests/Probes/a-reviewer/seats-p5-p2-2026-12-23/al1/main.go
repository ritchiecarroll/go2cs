// A struct of the same name as the other package's struct it embeds, and one of another name, over an interface that
// the other package embeds through an alias. The interface's unexported method is promoted with the rest.
package main

import (
	"fmt"

	"al1/api"
	"al1/lib"
)

type X1 struct{ lib.X1 }
type X2 struct{ lib.X2 }
type X3 struct{ *lib.X3 }
type X4 struct{ lib.X4 }

type Y1 struct{ lib.X1 }
type Y2 struct{ *lib.X2 }
type Y3 struct{ lib.X3 }
type Y4 struct {
	lib.X4
	tag string
}

func main() {
	x1, x2, x4 := X1{lib.New1(1)}, X2{lib.New2(2)}, X4{lib.New4(4)}
	l3 := lib.New3(3)
	x3 := X3{&l3}
	fmt.Println("01", x1.N(), x2.N(), x3.Area(), x4.N())
	fmt.Println("02", lib.CallAnon(x1), lib.CallNamed(x2), api.Hidden(x3), lib.CallNamed(x4), lib.CallAnon(x4), lib.CallNamed(x1))
	y1, y2, y3, y4 := Y1{lib.New1(5)}, Y2{&lib.X2{Own: lib.New4(6)}}, Y3{lib.New3(7)}, Y4{lib.New4(8), "t"}
	fmt.Println("03", y1.N(), y2.N(), y3.Area(), y4.N())
	fmt.Println("04", lib.CallAnon(y1), lib.CallNamed(y2), api.Hidden(y3), lib.CallNamed(y4))
	var vs = []any{x1, x2, x3, x4, y1, y2, y3, y4, &x1, 5}
	for i, v := range vs {
		_, a := v.(lib.Anon)
		_, n := v.(lib.Named)
		_, s := v.(api.Shape)
		_, f := v.(lib.Figure)
		fmt.Println("05", i, a, n, s, f)
	}
	var sh api.Shape = x3
	var fg lib.Figure = y3
	fmt.Println("06", sh.Area(), fg.Area(), api.Hidden(sh)+api.Hidden(fg))
	fmt.Printf("07 %T %T %T %T %v %v\n", x1, x3, y2, y4, x1, y4)
	f1, f2, f3 := x1.N, x3.Area, y4.N
	fmt.Println("08", f1(), f2(), f3())
}
