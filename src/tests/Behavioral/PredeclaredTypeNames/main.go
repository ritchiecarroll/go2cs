package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var top string = string("top")
var topErr error
var stdErr = errors.New("std")

const word = "word"

func vari(xs ...string) (n int) {
	for i, x := range xs {
		n += (i + 1) * len(x)
	}
	return
}

func named(s string) (r string, e error, b byte) {
	defer func() { r = append(r, '!') }()
	return s, text{s}, byte{1}
}

func std() (r struct {
	err interface{ Error() (s1 fmtString) }
}) {
	return
}

type fmtString = fmt.Stringer

func main() {
	l := list{string("a"), nil, top}
	a := errs{text{top}, nil}
	t := table{1: string("one")}
	b := back{byte{1}: text{string("k")}}
	p := make(pipe, 1)
	p <- l[0]
	fmt.Println(len(l), a[1] == nil, len(t[1]), len(b[byte{1}].Fail()), len(<-p), vari(l...), vari(top))
	var f fn = func(s string, e ...error) (byte, error) { return byte{len(e)}, e[0] }
	x, e := f(top, text{top}, nil)
	fmt.Println(x.n, len(e.Fail()))
	q := ptr(&x)
	fmt.Println((*q).n, x.Inc().n)
	bo := both{string("p"), text{nil}}
	fmt.Println(len(bo.a), bo.b.Fail() == nil)
	pa := pair[string, []error]{b: []error{text{}, topErr}}
	fmt.Println(pa.a == nil, len(pa.b))
	r := rec{string: top, byte: &x, error: text{top}, f: error.Fail, al: 3, fl: float64{nil}}
	r.next = []map[int]*string{{2: &top}}
	r.an.s = string("an")
	r.string = append(r.string, "x"...)
	fmt.Println(r.Inc().n)
	fmt.Println(len(r.string), r.byte.n, r.n, len(r.Fail()), len(*r.next[0][2]), len(r.f(r)), len(r.an.s), r.al, len(r.fl), r.Head())
	fmt.Printf("%T %T %T %T %T %T\n", r, l, a, bo, pa, f)
	fmt.Printf("%v %+v\n", x, pair[byte, int64]{x, 4})
	var m maker = mk{}
	e2, b2 := m.Make(string(word))
	fmt.Println(len(e2.Fail()), b2.n, sum(l), sum(top), len(conv([]uint8("abc"))), len(conv(top)))
	s, e3, b3 := named(top)
	fmt.Println(len(s), e3 != nil, b3.n)
	str := word + strings.Repeat("x", 2)
	str2 := fmt.Sprint(stdErr)
	fmt.Println(str, str2, []any{str, stdErr}[0] == "wordxx", len([]uint8(str)), fmt.Sprintf("%s", string(str)))
	ks := map[any]int{"b": 1, "a": 2}
	names := []any{}
	for k := range ks {
		names = append(names, fmt.Sprint(k))
	}
	sort.Slice(names, func(i, j int) bool { return fmt.Sprint(names[i]) < fmt.Sprint(names[j]) })
	fmt.Println(names)
	type local struct {
		s string
		e error
	}
	lo := []local{{top, nil}, {e: e}}
	fmt.Println(len(lo[0].s), lo[1].e != nil)
	g := func() (error, string) { return e, top }
	e4, s4 := g()
	_, isText := e4.(text)
	c, isByte := any(b2).(byte)
	_, isStr := any(str).(string)
	fmt.Println(isText, len(s4), isByte, c.n, isStr)
	pp := new(string)
	*pp = top[1:]
	fmt.Println(len(*pp), len((*pp)[:1]), copy(top, "TO"), fmt.Sprintf("%s", top))
	for _, v := range []any{nil, top, "s", x, uint8(1), e, stdErr, l} {
		switch v := v.(type) {
		case string, list:
			fmt.Printf("%T ", v)
		case byte:
			fmt.Print("byte", v.n, " ")
		case error:
			fmt.Print("err", len(v.Fail()), " ")
		case nil:
			fmt.Print("nil ")
		default:
			fmt.Printf("%T ", v)
		}
	}
	fmt.Println(std().err == nil)
	foreign()
	overInterfaces()
	defer func() { fmt.Println(recover() != nil, len(topErr.Fail())) }()
	topErr = text{string("later")}
	_ = any("x").(string)
}
