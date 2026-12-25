package main

import (
	"fmt"
	"sync"
	"unicode/utf8"

	"example.com/fstorec/dot"
)

type W func(string) int

type Sprinter func(string, ...any) string

type Decoder func(string) (rune, int)

type Scanner func(string, string, ...any) (int, error)

type Appender func([]byte, string, ...any) []byte

type Box[T any] struct{ v T }

func (b *Box[T]) Set(v T)      { b.v = v }
func (b *Box[T]) Get() T       { return b.v }
func (b Box[T]) With(v T) Box[T] { b.v = v; return b }

func NewBox[T any](v T) *Box[T] { return &Box[T]{v} }

type Pair[K comparable, V any] struct {
	K K
	V V
}

var _ W = utf8.RuneCountInString

var _, _ Sprinter = fmt.Sprintf, nil

var pa, pb W = utf8.RuneCountInString, utf8.RuneCountInString

var opts = struct {
	f  Sprinter
	in []W
}{fmt.Sprintf, []W{utf8.RuneCountInString}}

var tab = map[string]W{"a": utf8.RuneCountInString}

var arr = [...]Decoder{utf8.DecodeRuneInString}

var later W = pick(1)

func pick(int) W { return (utf8.RuneCountInString) }

var wg sync.WaitGroup

func use(w W, tag string) { fmt.Println(tag, w("ééé")); wg.Done() }

func (w W) method(o W) int { return w("é") + o("é") }

type user interface{ take(W, ...Sprinter) string }

type taker struct{}

func (taker) take(w W, s ...Sprinter) string { return fmt.Sprint(w("é"), len(s), s[0]("%d", 9)) }

func main() {
	var _ W = utf8.RuneCountInString
	var esc W = utf8.RuneCountInString
	pe := &esc
	*pe = (utf8.RuneCountInString)
	fmt.Println(pa("a"), pb("bb"), opts.f("%d", 1), opts.in[0]("é"), tab["a"]("é"), later("éé"), (*pe)("é"))
	r, n := arr[0]("éa")
	fmt.Println(r, n)
	b := NewBox[W](utf8.RuneCountInString)
	b.Set(utf8.RuneCountInString)
	b2 := Box[W]{utf8.RuneCountInString}
	b3 := Box[W]{v: utf8.RuneCountInString}
	b4 := b3.With(utf8.RuneCountInString)
	fmt.Println(b.Get()("é"), b.v("éé"), b2.v("é"), b3.Get()("é"), b4.v("ééé"))
	p := Pair[string, Sprinter]{"k", fmt.Sprintf}
	ps := []Pair[string, Sprinter]{{"k", fmt.Sprintf}, {K: "l", V: fmt.Sprintf}}
	pp := []*Pair[string, W]{{"k", utf8.RuneCountInString}, {V: utf8.RuneCountInString}}
	fmt.Println(p.V("%s", p.K), ps[0].V("%d", 2), ps[1].V("%d", 3), pp[0].V("é"), pp[1].V("éé"))
	an := struct{ f W }{utf8.RuneCountInString}
	an.f = utf8.RuneCountInString
	one := [1]W{utf8.RuneCountInString}
	two := [2][]W{{utf8.RuneCountInString}, {nil, utf8.RuneCountInString}}
	mm := map[string]map[int]W{"x": {1: utf8.RuneCountInString}}
	mm["x"][2] = utf8.RuneCountInString
	fmt.Println(an.f("é"), one[0]("é"), two[0][0]("é"), two[1][1]("éé"), mm["x"][1]("é"), mm["x"][2]("é"))
	wg.Add(3)
	go use(utf8.RuneCountInString, "go")
	wg.Add(-1)
	use(utf8.RuneCountInString, "call")
	defer func() { wg.Wait(); fmt.Println("done") }()
	defer use(utf8.RuneCountInString, "defer")
	wg.Add(1)
	var u user = taker{}
	fmt.Println(u.take(utf8.RuneCountInString, fmt.Sprintf), taker{}.take(utf8.RuneCountInString, fmt.Sprintf, fmt.Sprintf), W(utf8.RuneCountInString).method(utf8.RuneCountInString))
	var a, c int
	var sc Scanner = fmt.Sscanf
	k, err := sc("7 8", "%d %d", &a, &c)
	var ap Appender = fmt.Appendf
	fmt.Println(k, err, a, c, string(ap([]byte("x"), "%d", 1)))
	o := dot.Default()
	var ds dot.Sprinter = fmt.Sprintf
	o.Fmt = ds
	o.Count = dot.W(utf8.RuneCountInString)
	fmt.Println(dot.Pkg("é"), dot.Table["s"]("%d", 1), dot.Get()("%d", 2), o.Count("é"), o.Fmt("%d", 3))
	o.Count, o.Fmt = utf8.RuneCountInString, fmt.Sprintf
	dot.Table["t"] = fmt.Sprintf
	dot.Pkg = utf8.RuneCountInString
	fmt.Println(dot.Pkg("éé"), dot.Table["t"]("%d", 4), o.Count("é"), o.Fmt("%d", 5))
	if w := W(utf8.RuneCountInString); w != nil {
		w = utf8.RuneCountInString
		fmt.Println(w("if"))
	}
	for w := W(nil); w == nil; w = utf8.RuneCountInString {
		fmt.Println("loop")
	}
}
