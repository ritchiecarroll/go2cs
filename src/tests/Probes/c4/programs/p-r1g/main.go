package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

type Any any
type V interface{}
type Alias = any
type handler func(any) string
type rec struct {
	k V
	n string
}
type tree[K comparable, W any] struct{ m map[K]W }

func (t *tree[K, W]) put(k K, w W) *tree[K, W] { t.m[k] = w; return t }
func pairOf[A, B any](a A, b B) string         { return fmt.Sprintf("%T%v/%T%v", a, a, b, b) }
func ptr[T any](v T) *T                        { return &v }
func show(vs ...any)                           { fmt.Println(vs...) }
func fnv(f func(string) any) any               { return f("abc"[1:]) }
func multi() (a, b string, err error)          { return "abc"[1:], "abc"[:1], nil }
func gen[T any](v T, f func(T) string) string  { return f(v) }

type logger struct{ sb *strings.Builder }

func (l logger) log(s string, v any) { fmt.Fprintln(l.sb, s, v) }
func (l *logger) plog(vs ...any)     { fmt.Fprintln(l.sb, vs...) }

func main() {
	i := 1
	var a Any = "abc"[i:]
	var v V
	v = "abc"[i:]
	var al Alias = ("abc"[i:])
	fmt.Println(a, v, al, a == Any("abc"[i:]), V("abc"[i:]))
	h := (func(x any) string { return fmt.Sprintf("%T", x) })
	fmt.Println(h("abc"[i:]), (h)(("abc"[i:])))
	fmt.Println([]*rec{{"abc"[i:], "abc"[:i]}, {k: "abc"[i:]}}[0].k, map[V]rec{"abc"[i:]: {"abc"[i:], "abc"[i:]}})
	fmt.Println(pairOf[string]("abc"[i:], "xyz"[i:]), *ptr("abc"[i:]), *ptr[any]("abc"[i:]))
	t := &tree[string, any]{map[string]any{}}
	fmt.Println(t.put("abc"[i:], "abc"[:i]).put("abc"[:i], "x").m)
	tt := &tree[any, string]{map[any]string{}}
	tt.put("abc"[i:], "abc"[:i])
	fmt.Println(tt.m["bc"], tt.m["abc"[i:]])
	put := t.put
	put("zz"[i:], "zz"[i:])
	fmt.Println(len(t.m))
	f2 := pairOf[string, string]
	fmt.Println(f2("abc"[i:], "abc"[i:]))
	_ = "abc"[i:]
	var _ any = "abc"[i:]
	_, _ = "abc"[i:], "abc"[i:]
	x, y, err := multi()
	fmt.Println(x, y, err, errors.New("abc"[i:]))
	fmt.Println(fnv(func(s string) any { return s + "abc"[i:] }))
	r := func() (string, int) { return "abc"[i:], 2 }
	fmt.Println(r())
	k := func(b bool) any {
		if b {
			return "abc"[i:]
		}
		return nil
	}
	fmt.Println(k(true), k(false))
	var sb strings.Builder
	l := logger{&sb}
	var wg sync.WaitGroup
	func() {
		defer l.log("abc"[i:], "abc"[i:])
		defer l.plog("abc"[i:], 1)
		defer l.plog("abc"[i:])
		defer sb.WriteString("abc"[i:])
		m := map[any]int{"bc": 1}
		defer func() { fmt.Println(len(m)) }()
		defer delete(m, "abc"[i:])
		defer show("abc"[i:], "abc"[i:])
		defer show("abc"[i:])
	}()
	wg.Add(1)
	go func(vs ...any) { defer wg.Done(); show(vs...) }("abc"[i:], 1)
	wg.Wait()
	fmt.Print(sb.String())
	xs := []string{"bc", "a"}
	fmt.Println(slices.Contains(xs, "abc"[i:]), slices.Index(xs, "abc"[:i]), slices.Insert(xs, 1, "abc"[i:], "q"), append(xs, "abc"[i:], "z"))
	mm := map[string][]string{"bc": {"abc"[i:]}}
	fmt.Println(slices.Sorted(maps.Keys(mm)), strings.HasPrefix("abc"[i:], "b"), strings.Join([]string{"abc"[i:], "abc"[:i]}, "-"[0:]))
	fmt.Println(gen("abc"[i:], func(s string) string { return s + "!" }), gen("abc"[i:], strings.ToUpper))
	arr := [...]any{"abc"[i:], "abc"[:i]}
	arr[0], arr[1] = arr[1], "abc"[i:]
	fmt.Println(arr)
	if s := "abc"[i:]; s == "abc"[i:] && "abc"[i:] != "abc"[:i] {
		fmt.Println(s, strings.Repeat("abc"[i:], 2), cmpAny("abc"[i:]))
	}
	func() {
		defer func() { fmt.Println("r", recover()) }()
		defer panic("abc"[i:])
	}()
	var fs [2]func() any
	for j := range fs {
		fs[j] = func() any { return "abcdef"[j:] }
	}
	fmt.Println(fs[0](), fs[1]())
	fmt.Println(strings.Map(func(r rune) rune { return r + 1 }, "abc"[i:]), "日本"[3:], []rune("日本"[3:]), "a\xffb"[i:] == "\xffb", fmt.Sprintf("%x", "a\xffb"[i:]))
	var bad any = "a\xffb"[i:]
	fmt.Println(bad == "\xffb", fmt.Sprintf("%q", bad))
	for j, c := range "a\xffb"[i:] {
		fmt.Print(j, c, " ")
	}
	fmt.Println("x\x00y"[i:] == "\x00y")
}
func cmpAny(x any) bool { return x == "abc"[1:] && "abc"[1:] == x }
