package main

import "fmt"

// n. The type name of a type instantiated through the pointer-method idiom carries Go's own arguments, *T included,
// whether the C# type drops PT (Tagged) or holds a shape witness in its place (Box, Holder).
func typeNames() {
	var t Tagged[Label, *Label]
	var b Box[Label, *Label]
	var h Holder[Num, *Num]
	fmt.Printf("%T %T %T\n", t, b, h)
	fmt.Printf("%T %T\n", &t, []Box[Num, *Num]{})
	b.Put("x")
	fmt.Printf("%v %v\n", t, b)
	fmt.Printf("%#v %#v\n", t, b)
	var a any = t
	_, ok := a.(Tagged[Label, *Label])
	fmt.Println(ok)
	fmt.Println(bridgedNames[Tally]())
}

// o. The same types instantiated where PT is the wider SetGetter[T]: Box's Setter[T] takes PT through a bridge witness,
// and the name is still Go's.
func bridgedNames[T any, PT SetGetter[T]]() string {
	var b Box[T, PT]
	var t Tagged[T, PT]
	return fmt.Sprintf("%T %T", b, t)
}
