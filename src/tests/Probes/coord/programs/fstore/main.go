package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"example.com/fstore/lib"
)

type W func(string) int

type Sprinter func(format string, args ...any) string

type Failer func(format string, args ...any) error

type Printer func(io.Writer, string, ...any) (int, error)

type plain = func(string) int

type Options struct {
	Format Sprinter
	Fail   Failer
	To     Printer
	Upper  func(string) string
}

var pkg W = utf8.RuneCountInString

var boxed W = utf8.RuneCountInString

var pkgS, pkgE = Sprinter(fmt.Sprintf), Failer(fmt.Errorf)

func ret() W                { return utf8.RuneCountInString }
func ret2() (W, error)      { return utf8.RuneCountInString, nil }
func named() (w W, n int)   { w = utf8.RuneCountInString; n = 1; return }
func foreign() lib.Def      { return utf8.RuneCountInString }
func generic[F any](f F) F  { return f }
func pick(b bool) (f lib.Logger) {
	if b {
		return fmt.Sprintf
	}
	f = fmt.Sprintf
	return
}

func defaults(o *Options) {
	if o.Format == nil {
		o.Format = fmt.Sprintf
	}
	if o.Fail == nil {
		o.Fail = fmt.Errorf
	}
	if o.To == nil {
		o.To = fmt.Fprintf
	}
	if o.Upper == nil {
		o.Upper = strings.ToUpper
	}
}

func call(w W) int { return w("héé") }

func calls(ws ...W) (n int) {
	for _, w := range ws {
		n += w("héé")
	}
	return
}

func main() {
	p := &boxed
	fmt.Println(pkg("héé"), (*p)("ab"), ret()("é"), foreign()("éé"), pkgS("%d", 1), pkgE("%d", 2))
	*p = utf8.RuneCountInString
	r, err := ret2()
	n, k := named()
	fmt.Println(r("abc"), err, n("x"), k, pick(true)("%s", "t"), pick(false)("%s", "f"))
	var l W = utf8.RuneCountInString
	var m W
	m = utf8.RuneCountInString
	h := lib.Holder{F: utf8.RuneCountInString}
	h.F = utf8.RuneCountInString
	h2 := &lib.Holder{utf8.RuneCountInString}
	fmt.Println(l("é"), m("éé"), h.F("ééé"), h2.F("é"))
	s := []W{utf8.RuneCountInString, nil}
	s[1] = utf8.RuneCountInString
	a := [2]W{1: utf8.RuneCountInString}
	a[0] = utf8.RuneCountInString
	kv := map[string]W{"a": utf8.RuneCountInString}
	kv["b"] = utf8.RuneCountInString
	c := make(chan W, 2)
	c <- utf8.RuneCountInString
	x, y := W(nil), 0
	x, y = utf8.RuneCountInString, 2
	s = append(s, utf8.RuneCountInString)
	fmt.Println(s[0]("é"), s[1]("éé"), s[2]("é"), a[0]("é"), a[1]("é"), kv["a"]("é"), kv["b"]("éé"), (<-c)("é"), x("é"), y)
	o := Options{}
	defaults(&o)
	var e error = o.Fail("wrapped: %w", io.EOF)
	fmt.Println(o.Format("%05d", 42), e, errors.Is(e, io.EOF), o.Upper("up"))
	o.To(os.Stdout, "%s-%d\n", "to", 7)
	fmt.Println(call(utf8.RuneCountInString), calls(utf8.RuneCountInString, utf8.RuneCountInString), generic[W](utf8.RuneCountInString)("éé"), generic(utf8.RuneCountInString)("é"))
	var i any = W(utf8.RuneCountInString)
	w, ok := i.(W)
	var pl plain = utf8.RuneCountInString
	var un func(string) int = utf8.RuneCountInString
	l = un
	func() { l = pl }()
	fmt.Printf("%d %v %T %d\n", w("ééé"), ok, i, l("éé"))
	f := func() W { return utf8.RuneCountInString }
	g := func(b bool) Sprinter {
		switch {
		case b:
			return fmt.Sprintf
		default:
			return Sprinter(fmt.Sprintf)
		}
	}
	defer func(w W) { fmt.Println(w("deferred")) }(utf8.RuneCountInString)
	fmt.Println(f()("é"), g(true)("%x", 255), g(false)("%o", 8))
}
