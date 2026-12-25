package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"P3F3/lib"
)

type local struct{ n int }

func main() {
	var g1 lib.Getter[int] = lib.Box[int]{V: 1}
	var g2 lib.Getter[string] = lib.Box[string]{V: "s"}
	var g3 lib.Getter[[]string] = lib.Box[[]string]{V: []string{"a"}}
	pm := &lib.Box[map[string][]string]{V: map[string][]string{"k": {"v"}}}
	var g4 lib.Getter[map[string][]string] = pm
	var g5 lib.Getter[local] = lib.Box[local]{V: local{3}}
	var g6 lib.Getter[*local] = &lib.Box[*local]{V: &local{4}}
	var g7 lib.Getter[func(string) string] = lib.Box[func(string) string]{V: strings.ToUpper}
	var g8 lib.Getter[struct{ X string }] = lib.Box[struct{ X string }]{V: struct{ X string }{"x"}}
	var g9 lib.Getter[any] = lib.Box[any]{V: "anyv"}
	var g10 lib.Getter[error] = &lib.Box[error]{V: errors.New("e")}
	var g11 lib.Getter[time.Duration] = lib.Box[time.Duration]{V: time.Second}
	var g12 lib.Getter[lib.Box[int]] = lib.Box[lib.Box[int]]{V: lib.Box[int]{V: 5}}
	var g13 lib.Getter[[2]string] = lib.Box[[2]string]{V: [2]string{"p", "q"}}
	fmt.Println(g1.Get(), g2.Get(), g3.Get(), g4.Get(), g5.Get().n, g6.Get().n, g7.Get()("up"), g8.Get().X, g9.Get(), g10.Get(), g11.Get(), g12.Get().V, g13.Get())
	back, ok := g4.(*lib.Box[map[string][]string])
	_, no := any(g4).(*lib.Box[int])
	fmt.Printf("%T %T %v %v %v\n", g1, g4, ok, no, back == pm)
	var s1 lib.Setter[int] = &lib.Box[int]{}
	bs := &lib.Box[string]{}
	var s2 lib.Setter[string] = bs
	s1.Set(4)
	s2.Set("set")
	fmt.Println(bs.V, s1.(lib.Getter[int]).Get())
	var p1 lib.Getter[int] = lib.Pair[int, int]{A: 1, B: 2}
	var p2 lib.Getter[bool] = lib.Pair[string, bool]{A: "a", B: true}
	fmt.Println(p1.Get(), p2.Get())
	var c1 lib.Conv[int, int] = lib.Ider[int]{}
	var c2 lib.Conv[string, string] = lib.Ider[string]{}
	fmt.Println(c1.Do(9), c2.Do("d"))
}
