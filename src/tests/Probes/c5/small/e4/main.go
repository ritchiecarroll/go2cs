package main

import (
	"fmt"
	"unicode/utf8"

	"example.com/e4/lib"
)

type W func(string) int
type H struct{ F W }

func take(w W) int            { return w("éé") }
func vari(w ...W) int         { return w[0]("éé") }

func ret() W           { return utf8.RuneCountInString }
func ret2() (W, error) { return utf8.RuneCountInString, nil }
func named() (w W)     { w = utf8.RuneCountInString; return }

var pkg W = utf8.RuneCountInString

func main() {
	var l W = utf8.RuneCountInString
	var m W
	m = utf8.RuneCountInString
	h := H{F: utf8.RuneCountInString}
	h.F = utf8.RuneCountInString
	p := &H{utf8.RuneCountInString}
	p.F = utf8.RuneCountInString
	s := []W{utf8.RuneCountInString}
	s[0] = utf8.RuneCountInString
	s = append(s, utf8.RuneCountInString)
	k := map[string]W{"a": utf8.RuneCountInString}
	k["b"] = utf8.RuneCountInString
	c := make(chan W, 1)
	c <- utf8.RuneCountInString
	arr := [2]W{utf8.RuneCountInString}
	lib.Def = utf8.RuneCountInString
	r2, _ := ret2()
	x, y := W(utf8.RuneCountInString), 1
	x, y = utf8.RuneCountInString, 2
	if x == nil {
		x = utf8.RuneCountInString
	}
	fmt.Println(l("é"), m("é"), h.F("é"), p.F("é"), s[1]("é"), k["b"]("é"), (<-c)("é"), arr[0]("é"), lib.Def("é"), r2("é"), x("é"), y,
		take(utf8.RuneCountInString), vari(utf8.RuneCountInString), ret()("é"), named()("é"), pkg("é"))
}
