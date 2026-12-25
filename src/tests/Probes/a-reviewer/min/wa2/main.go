package main

import "fmt"

type Name string
type R struct{}
type List[T any] struct{ items []T }

const empty = ""
const ab = "a" + "b"

func vari(v ...Name) string      { return fmt.Sprintf("%q:%T", v, v) }
func (R) vari(v ...Name) string  { return fmt.Sprintf("%q:%T", v, v) }
func gvari[T any](v ...T) string { return fmt.Sprintf("%q:%T", v, v) }
func (l *List[T]) Add(v ...T) string {
	l.items = append(l.items, v...)
	return fmt.Sprintf("%q:%T", l.items, l.items)
}

func main() {
	fmt.Println("01 function, cast on the empty literal", vari("x", Name("")))
	fmt.Println("02 function, cast on the expression", vari("x", Name("a"+"b")))
	fmt.Println("03 method, cast", R{}.vari("x", Name("")), R{}.vari("x", Name("a"+"b")))
	fmt.Println("04 generic function, cast", gvari[Name]("x", Name("")), gvari[Name]("x", Name("a"+"b")))
	fmt.Println("05 generic method, cast", (&List[Name]{}).Add("x", Name("")), (&List[Name]{}).Add("x", Name("a"+"b")))
	fmt.Println("06 named constants", vari("x", empty), vari("x", ab), R{}.vari("x", empty), gvari[Name]("x", ab), (&List[Name]{}).Add("x", empty, ab))
	fmt.Println("07 both cast", vari(Name(""), Name("")), vari(Name("s")+"t", Name("")))
	fmt.Println("08 a slice spread", vari([]Name{"x", "", "a" + "b"}...))
	e := Name("")
	fmt.Println("09 a variable", vari("x", e), (&List[Name]{}).Add("x", e))
}
