package main

import (
	"fmt"

	"P3RU/lib/tlib"
	"P3RU/lib/ulib"
)

type own struct{ n int }

type u1 struct{ ulib.Top }
type u2 struct {
	ulib.Top
	own
}
type u3 struct{ ulib.Wrapped }
type u4 struct{ *ulib.Top }
type u5 struct{ ulib.TopV }
type u6[T any] struct {
	ulib.Top
	t T
}
type u7 struct {
	ulib.Top
	tlib.V
}

func show(name string, value any) {
	here := "no"
	if s, ok := value.(tlib.Sealed); ok {
		here = s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, tlib.IsSealed(value), tlib.IsSealer(value), tlib.Kind(value), here)
}

func main() {
	top := ulib.New("top")
	v := tlib.V{Name: "v"}

	show("u1", u1{top})
	show("*u1", &u1{top})
	show("u2", u2{top, own{1}})
	show("*u2", &u2{top, own{1}})
	show("u3", u3{ulib.Wrapped{Top: top}})
	show("*u3", &u3{ulib.Wrapped{Top: top}})
	show("u4", u4{&top})
	show("*u4", &u4{&top})
	show("u5", u5{ulib.TopV{V: v}})
	show("*u5", &u5{ulib.TopV{V: v}})
	show("u6", u6[int]{top, 1})
	show("*u6", &u6[string]{top, "s"})
	show("u7", u7{top, v})
	show("*u7", &u7{top, v})
	show("top", top)
	show("*top", &top)
	fmt.Println(u1{top}.Name, u1{top}.Decode())
}
