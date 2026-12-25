package main

import "fmt"

type Name string
type List[T any] struct{ items []T }

func (l *List[T]) Add(v ...T) { l.items = append(l.items, v...) }
func (l *List[T]) One(v T)    { l.items = append(l.items, v) }
func vari(v ...Name) int      { return len(v) }
func one(n Name) int          { return len(n) }
func gvari[T any](v ...T) int { return len(v) }
func gone[T any](a, b T) int  { return 2 }

func s01() any { l := &List[Name]{}; l.Add("x", ""); return len(l.items) }
func s02() any { l := &List[Name]{}; l.Add(""); return len(l.items) }
func s03() any { l := &List[Name]{}; l.One(""); return len(l.items) }
func s04() any { return vari("x", "") }
func s05() any { return vari("") }
func s06() any { return one("") }
func s07() any { return gvari[Name]("x", "") }
func s08() any { return gone[Name]("", "x") }
func s09() any { l := &List[Name]{}; l.Add("x", "y"); return l.items }
func s10() any { return []Name{"", "a"} }
func s11() any { m := map[Name]Name{"": ""}; return len(m) }
func s12() any { var n Name = ""; return n == "" }
func s13() any { l := &List[string]{}; l.Add("x", ""); return len(l.items) }
func s14() any { l := &List[Name]{}; l.Add("", "x"); return len(l.items) }

func main() {
	fmt.Println(s01(), s02(), s03(), s04(), s05(), s06(), s07(), s08(), s09(), s10(), s11(), s12(), s13(), s14())
}
