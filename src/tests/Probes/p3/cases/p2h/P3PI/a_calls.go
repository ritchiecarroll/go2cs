package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"P3PI/lib/plib"
)

func b1[T plib.Big](x T) string { return plib.Name(x) }
func b2[T big](x T) string      { return plib.Name(x) }
func b3[T sink](x T) int        { return plib.Wr(x, "abc") }
func b4[T io.ReadWriter](x T) int {
	return plib.Wr(x, "abcd") + plib.Rd(x)
}
func b5[T rw](x T) int { return plib.Wr(x, "abcde") + plib.Rd(x) }

func k1[T myStr](x T) string                        { return plib.Kind(x) }
func k2[T interface{ String() string }](x T) string { return plib.Kind(x) }
func s1[T myStr](x, y T) bool                       { return plib.Same(x, y) }
func s2[T big](x, y T) bool                         { return plib.Same(x, y) }

func kinds() {
	s := small(3)
	p := pair{1, 2}
	var np *opt
	var ns myStr
	fmt.Println(k1(s), k1(p), k1(myStr(np)), k1(ns), k1(myStr(s)), k1[fmt.Stringer](p))
	fmt.Println(k2(s), k2(p))
	fmt.Println(s1(s, s), s1(s, small(4)), s1(p, p), s1(p, pair{1, 3}), s1(myStr(np), myStr(np)), s1[myStr](np, &opt{}), s1[myStr](s, p), s1[myStr](p, p), s2(s, s), s2(big(s), big(s)), s2[big](s, small(4)))
	var e embMy = s
	var en embMy
	var b big = s
	var pb plib.Big = s
	fmt.Println(plib.Kind(e), plib.Kind(en), plib.Kind(b), plib.Kind(pb), plib.Kind(embMy(np)), plib.Same(e, e), plib.Same(e, embMy(small(3))), plib.Same(e, embMy(p)), plib.Same(b, big(s)), plib.Same(pb, pb))
}

func calls() {
	s := small(3)
	var pb plib.Big = s
	var b big = s
	var k sink = &bytes.Buffer{}
	var rwc io.ReadWriteCloser = nopCloser{&bytes.Buffer{}}
	var r rw = &bytes.Buffer{}
	var sr io.Reader = strings.NewReader("xyz")
	fmt.Println(plib.Name(pb), plib.Name(b), plib.Wr(k, "ab"), plib.Wr(rwc, "abc"), plib.Rd(rwc), plib.Wr(r, "abcdef"), plib.Rd(r), plib.Rd(sr))
	fmt.Println(b1(pb), b1(s), b2(b), b2(s), b3(k), b5(r))
}
