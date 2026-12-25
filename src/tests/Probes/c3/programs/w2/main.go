package main

import "fmt"

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T)              { b.v = v }
func Map[A, B any](a A, f func(A) B) B { return f(a) }
func opt[T any](p *T, v T) T           { return v }
func ptr[T any](v T) *T                { return &v }
func two[K comparable, V any](k K, v ...V) map[K][]V {
	return map[K][]V{k: v}
}

type E interface{ ~string }

func up[S E](s S) S { return s + "!" }

func main() {
	i := 1
	b := &Box[any]{}
	b.Set("abc"[i:])
	c := &Box[string]{}
	c.Set("abc"[i:])
	fmt.Println(b.v, c.v)
	fmt.Println(Map(2, func(n int) string { return "abc"[n:] }), Map(2, func(n int) any { return "abc"[n:] }))
	s := "x"
	fmt.Println(opt(&s, "abc"[i:]), *ptr("abc"[i:]), two("abc"[i:], "abc"[:i], "z"[i:]), up("abc"[i:]))
	g := func(f func(string, any) string) string { return f("abc"[i:], "abc"[:i]) }
	fmt.Println(g(func(s string, a any) string { return s + fmt.Sprint(a) }))
	switch "abc" {
	case "abcd"[:3]:
		fmt.Println("literal tag")
	}
	switch "bc" {
	case "x", "abc"[i:]:
		fmt.Println("literal tag, two labels")
	default:
		fmt.Println("none")
	}
	switch x := "abc"[i:]; x {
	case "abc"[i:]:
		fmt.Println("both")
	}
	switch "abc"[i:] {
	case "a"[i:], "xbc"[i:]:
		fmt.Println("sliced label")
		fallthrough
	default:
		fmt.Println("default")
	}
	switch "abcdef"[1:][:2] {
	case "bc":
		fmt.Println("nested")
	}
	switch ("ab" + "cd")[i:] {
	case "bcd":
		fmt.Println("concat")
	}
	switch "abc"[i:] + "d" {
	case "bcd":
		fmt.Println("concat 2")
	}
	fmt.Println("abcdef"[1:][:2] == "bc", "abcdef"[1:][:2]+"!", "abcdef"[1:][:2] < "bd", ("ab" + "cd")[i:] == "bcd")
	const digits = "0123456789"
	switch digits[i:3] {
	case "12":
		fmt.Println("const name")
	}
	for i, r := range digits[i:3] {
		fmt.Print(i, r, " ")
	}
	var a any = digits[8:]
	fmt.Println(a, ptr(digits[8:]) != nil)
	type rec struct {
		a any
		n string
	}
	rs := map[string]*rec{"k": {"abc"[i:], "abc"[:i]}, "abc"[i:]: {a: "abc"[:i]}}
	fmt.Println(*rs["k"], *rs["bc"])
	m := map[any]string{}
	m["abc"[i:]] = "abc"[:i]
	_, ok := m["bc"]
	delete(m, "abc"[i:])
	fmt.Println(ok, len(m))
	func() {
		defer func() { fmt.Println(recover() == "bc") }()
		defer panic("abc"[i:])
	}()
	func() {
		defer func() { r, ok := recover().(string); fmt.Println(r, ok) }()
		panic("abc"[i:])
	}()
	if v, ok := any("abc"[i:]).(string); ok {
		fmt.Println(v)
	}
	println("abc"[i:])
}

func init() {
	i := 1
	switch "ab" + "c" {
	case "abcd"[:3]:
		fmt.Println("concat tag")
	}
	switch ("abc") {
	case "abcd"[:i+2]:
		fmt.Println("paren tag")
		fallthrough
	case "q":
		fmt.Println("fell")
	}
	switch "a" + "bc"[i:] {
	case "ac":
		fmt.Println("mixed")
	}
}
