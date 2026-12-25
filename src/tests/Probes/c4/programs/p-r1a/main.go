package main

import "fmt"

type S string
type runes []rune
type myRune rune
type box[T any] struct{ v T }

func (b *box[T]) Set(v T)          { b.v = v }
func (b *box[T]) Both(v T, w any)  { b.v = v; fmt.Println(w) }
func (b box[T]) With(v T) box[T]   { b.v = v; return b }
func id[T any](v T) T              { return v }
func pairOf[A, B any](a A, b B) string { return fmt.Sprintf("%v/%v", a, b) }
func first[T any](xs ...T) T       { return xs[0] }
func conv[T ~string]() T           { return T("abcdef"[2:]) }
func eq[T ~string](v T) bool       { return v == T("abc"[1:]) && v == "bc" }

var one = 1
var pkg = "abcdef"[1:]
var pkgAny any = "abcdef"[2:]
var pa, pb = "abcdef"[1:], "xyz"[one:]

func named() (r any)    { return "abcdef"[one:] }
func namedS() (r string) { r = "abcdef"[one:]; return }
func two() (string, any) { return "abcdef"[one:], "xyz"[one:] }

func main() {
	f := func() string { return "abcdef"[1:] }
	g := func(i int) any { return "abcdef"[i:] }
	h := func(i int) string { if i > 0 { return "abcdef"[i:] }; return "no" }
	fmt.Println(f(), g(2), h(1), h(0), pkg, pkgAny, pa, pb, named(), namedS())
	fmt.Println(two())
	var b box[string]
	b.Set("abcdef"[one:])
	fmt.Println(b.v, b.With("abcdef"[3:]).v)
	b.Both("abc"[one:], "def"[one:])
	bs := box[string]{"abc"[one:]}
	fmt.Println(bs, box[any]{"abc"[one:]})
	fmt.Println(id("abc"[one:]), id[string]("abc"[one:]), id[any]("abc"[one:]), pairOf("abc"[one:], 1), pairOf[string, any]("abc"[one:], "q"[0:]))
	fmt.Println(first("abc"[one:], "x"), first("x", "abc"[one:]))
	fmt.Println(conv[S](), eq(S("bc")), S("abcdef"[one:]), string("abcdef"[one:]))
	fmt.Println([]rune("héllo"[one:]), runes("abc"[one:]), []myRune("abc"[one:]), []byte("abc"[one:]))
	x, y := "abc"[one:], 5
	fmt.Println(x, y)
	x, y = "abcd"[one:], 6
	fmt.Println(x, y)
	var a, c any = "abc"[one:], "abd"[one:]
	fmt.Println(a, c, a == "bc"[0:], "bd"[0:] == c, a != "bc")
	fmt.Println("abc"[one:]+"def"[one:], "abc"[one:]+x, x+"abc"[one:], "abc"[one:]+"z")
	fmt.Println(len("abc"[one:]), "abc"[one:] < "bd"[0:], "abc"[one:] == "bc"[0:], "abc"[1:] == "bc")
	ch := make(chan string, 2)
	ch <- "abc"[one:]
	select {
	case ch <- "xyz"[one:]:
	default:
	}
	fmt.Println(<-ch, <-ch)
	ca := make(chan any, 1)
	select {
	case ca <- "xyz"[one:]:
	}
	fmt.Println(<-ca)
	m := map[any]int{"bc": 4, "xyz"[one:]: 5}
	fmt.Println(m["abc"[one:]], m["yz"])
	delete(m, "xyz"[one:])
	ms := map[string]string{"abc"[one:]: "xyz"[one:]}
	ms["q"[0:]] = "w"[0:]
	fmt.Println(len(m), ms, ms["abc"[one:]])
	st := struct {
		s string
		v any
	}{"abc"[one:], "abd"[one:]}
	fmt.Println(st, struct{ v any }{v: "abc"[one:]})
	for i, r := range "aéz"[one:] {
		fmt.Print(i, ":", r, " ")
	}
	for i := range "aéz"[one:] {
		fmt.Print(i, " ")
	}
	for range "abc"[one:] {
		fmt.Print("x")
	}
	fmt.Println()
	fmt.Println([]any{"abc"[one:], 2}, []string{"abc"[one:]}, [][]any{{"abc"[one:]}}, [2]any{1: "abc"[one:]}, map[string]any{"k": "abc"[one:]})
	fmt.Println(min("abc"[one:], "b"), max("abc"[one:], x))
	defer fmt.Println("deferred", "abc"[one:])
	defer func(s string, v any) { fmt.Println(s, v) }("abc"[one:], "abd"[one:])
	done := make(chan bool)
	go func(s string) { fmt.Println(s); done <- true }("abc"[one:])
	<-done
	fmt.Printf("%s %v %T\n", "abc"[one:], "abc"[one:], "abc"[one:])
	var e error = fmt.Errorf("abc"[0:]+"%d", 1)
	fmt.Println(e)
	switch v := any("abc"[one:]).(type) {
	case string:
		fmt.Println("string", v)
	}
	z := any("abc"[one:]).(string)
	fmt.Println(z, append([]byte("x"), "abc"[one:]...), append([]string{}, "abc"[one:]), append([]any{}, "abc"[one:]))
	buf := make([]byte, 2)
	fmt.Println(copy(buf, "abc"[one:]), buf)
	pp := &box[string]{"abc"[one:]}
	pp.v = "abd"[one:]
	pp.v += "abd"[one:]
	fmt.Println(pp.v)
	var an any
	an = "abc"[one:]
	fmt.Println(an)
	func() { defer func() { fmt.Println(recover()) }(); panic("abc"[one:]) }()
}
