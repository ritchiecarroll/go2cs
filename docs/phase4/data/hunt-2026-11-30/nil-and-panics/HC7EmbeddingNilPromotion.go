package main

import "fmt"

type Inner struct{ N int }

func (i *Inner) PName() string {
	if i == nil {
		return "nil inner"
	}
	return fmt.Sprint("inner", i.N)
}
func (i Inner) VName() string { return fmt.Sprint("v", i.N) }

type Outer struct {
	*Inner
	Tag string
}

type Talker interface{ Talk() string }

type Holder struct {
	Talker
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	o := Outer{Tag: "t"}
	fmt.Println(o.PName())
	fmt.Printf("%v %+v\n", o, o)
	try("value method via nil embedded ptr", func() { fmt.Println(o.VName()) })
	try("field via nil embedded ptr", func() { fmt.Println(o.N) })
	var h Holder
	try("nil embedded iface", func() { fmt.Println(h.Talk()) })
	o2 := Outer{&Inner{5}, "x"}
	f := o2.PName
	o2.Inner = &Inner{6}
	fmt.Println(f(), o2.PName())
	g := (*Inner).PName
	fmt.Println(g(nil), g(o2.Inner))
}
