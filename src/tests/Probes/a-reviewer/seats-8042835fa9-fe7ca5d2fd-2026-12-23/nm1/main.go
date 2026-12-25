// Stores into a map held in a map: every kind of value, every place a statement can stand, and the order of evaluation.
package main

import (
	"errors"
	"fmt"
	"sort"
)

type E struct{ s string }

func (e *E) Error() string { return "E:" + e.s }

type Str interface{ String() string }

type N int

func (n N) String() string { return fmt.Sprint("N", int(n)) }

type MM map[string]map[string]any

type Inner map[string]int

type Holder struct {
	m  map[string]map[string]any
	pm *map[string]map[int]string
}

var trace []string

func tr(s string) string { trace = append(trace, s); return s }
func ti(s string, n int) int {
	trace = append(trace, s)
	return n
}
func tm(s string, m map[string]map[string]int) map[string]map[string]int {
	trace = append(trace, s)
	return m
}

func show(m any) string {
	switch t := m.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := ""
		for _, k := range keys {
			out += fmt.Sprintf("%s=%T:%v ", k, t[k], t[k])
		}
		return out
	}
	return fmt.Sprintf("%T:%v", m, m)
}

func run(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panic:", r, "| trace:", trace)
		}
	}()
	trace = nil
	fmt.Println(name, "|", f())
}

func two() (int, string) { return 4, "four" }

func main() {
	run("01 constants into any", func() string {
		m := map[string]map[string]any{"a": {}}
		const c = 7
		const tc int64 = 8
		m["a"]["int"] = 5
		m["a"]["rune"] = 'x'
		m["a"]["float"] = 1.5
		m["a"]["string"] = "s"
		m["a"]["bool"] = true
		m["a"]["const"] = c
		m["a"]["typed"] = tc
		m["a"]["expr"] = c*2 + 1
		m["a"]["shift"] = 1 << 4
		m["a"]["neg"] = -3
		m["a"]["cplx"] = 2i
		m["a"]["nil"] = nil
		m["a"]["big"] = 1 << 40
		m["a"]["cmp"] = c > 3
		m["a"]["cat"] = "a" + "b"
		_, isInt := m["a"]["int"].(int)
		_, isR := m["a"]["rune"].(rune)
		_, isS := m["a"]["string"].(string)
		return show(m["a"]) + fmt.Sprint(isInt, isR, isS)
	})
	run("02 variables and expressions into any", func() string {
		m := map[string]map[string]any{"a": {}}
		i, u8, f32, s, b := 3, uint8(4), float32(1.5), "str", []byte("bs")
		var e error = &E{"x"}
		var n N = 5
		p := &E{"p"}
		arr := [2]int{1, 2}
		m["a"]["i"] = i
		m["a"]["u8"] = u8
		m["a"]["f32"] = f32
		m["a"]["s"] = s
		m["a"]["b"] = string(b)
		m["a"]["e"] = e
		m["a"]["n"] = n
		m["a"]["p"] = p
		m["a"]["arr"] = arr
		m["a"]["sum"] = i + 1
		m["a"]["u8sum"] = u8 + 1
		m["a"]["shl"] = 1 << i
		m["a"]["shlu"] = u8 << 1
		m["a"]["len"] = len(s)
		m["a"]["conv"] = int64(i)
		m["a"]["idx"] = s[0]
		m["a"]["sl"] = s[1:]
		m["a"]["fn"] = N.String
		m["a"]["call"] = n.String()
		m["a"]["lit"] = E{"lit"}
		m["a"]["map"] = map[string]int{"k": 1}
		arr[0] = 9
		_, isN := m["a"]["n"].(N)
		_, isStr := m["a"]["n"].(Str)
		_, isE := m["a"]["p"].(error)
		_, isU := m["a"]["idx"].(byte)
		m["a"]["fn"] = nil
		return show(m["a"]) + fmt.Sprint(isN, isStr, isE, isU)
	})
	run("03 values into an interface, a pointer, a named numeric", func() string {
		me := map[string]map[string]error{"a": {}}
		ms := map[int]map[int]Str{1: {}}
		mf := map[string]map[string]float64{"a": {}}
		mn := map[string]map[string]N{"a": {}}
		mp := map[string]map[string]*E{"a": {}}
		mb := map[string]map[string][]byte{"a": {}}
		mi := map[string]map[string]int64{"a": {}}
		mu := map[string]map[string]uint8{"a": {}}
		p := &E{"p"}
		var n N = 2
		i := 3
		me["a"]["p"] = p
		me["a"]["new"] = errors.New("new")
		me["a"]["lit"] = &E{"lit"}
		me["a"]["nil"] = nil
		ms[1][1] = n
		ms[1][2] = N(7)
		mf["a"]["c"] = 5
		mf["a"]["v"] = float64(i) / 2
		mn["a"]["c"] = 5
		mn["a"]["v"] = n + 1
		mp["a"]["p"] = p
		mp["a"]["nil"] = nil
		mb["a"]["s"] = []byte("xy")
		mb["a"]["nil"] = nil
		mi["a"]["c"] = 1 << 40
		mi["a"]["v"] = int64(i)
		mu["a"]["c"] = 255
		mu["a"]["v"] = uint8(i) << 7
		return fmt.Sprint(me["a"]["p"], me["a"]["new"], me["a"]["lit"], me["a"]["nil"] == nil, len(me["a"]), ms[1][1], ms[1][2], mf["a"], mn["a"]["c"], mn["a"]["v"], mp["a"]["p"].s, mp["a"]["nil"] == nil, string(mb["a"]["s"]), mb["a"]["nil"] == nil, mi["a"], mu["a"])
	})
	run("04 arrays and structs are copied", func() string {
		ma := map[string]map[string][2]int{"a": {}}
		mst := map[string]map[string]E{"a": {}}
		arr := [2]int{1, 2}
		st := E{"one"}
		ma["a"]["x"] = arr
		mst["a"]["x"] = st
		arr[0] = 9
		st.s = "two"
		ma["a"]["y"] = ma["a"]["x"]
		ma["a"]["z"] = arr
		return fmt.Sprint(ma["a"], mst["a"], arr, st)
	})
	run("05 order of evaluation", func() string {
		m := map[string]map[string]int{"a": {}}
		tm("map", m)[tr("a")][tr("b")] = ti("value", 5)
		return fmt.Sprint(trace, m)
	})
	run("06 order with a missing inner map", func() string {
		m := map[string]map[string]int{}
		tm("map", m)[tr("zz")][tr("b")] = ti("value", 5)
		return "not reached"
	})
	run("07 order with a nil outer map", func() string {
		var m map[string]map[string]int
		tm("map", m)[tr("a")][tr("b")] = ti("value", 5)
		return "not reached"
	})
	run("08 value reads the map it stores into", func() string {
		m := map[string]map[string]int{"a": {"x": 1}}
		m["a"]["y"] = m["a"]["x"] + len(m["a"])
		m["a"]["x"] = len(m["a"]) * 10
		k := "a"
		m[k]["z"] = func() int { return len(k) + 3 }()
		return fmt.Sprint(m, k)
	})
	run("09 three levels, a named map, a struct field, a pointer", func() string {
		m3 := map[int]map[int]map[int]any{1: {2: {}}}
		m3[1][2][3] = 5
		m3[1][4] = map[int]any{}
		m3[1][4][5] = "s"
		mm := MM{"a": {}}
		mm["a"]["i"] = 6
		h := Holder{m: map[string]map[string]any{"a": {}}}
		h.m["a"]["i"] = 7
		ph := &h
		ph.m["a"]["j"] = 'j'
		inner := map[string]map[int]string{"a": {}}
		h.pm = &inner
		(*h.pm)["a"][1] = "one"
		named := map[string]Inner{"a": {}}
		named["a"]["n"] = 8
		sl := []map[string]any{{}}
		sl[0]["i"] = 9
		ms := map[string][]any{"a": make([]any, 1)}
		ms["a"][0] = 10
		_, ok := m3[1][2][3].(int)
		_, ok2 := sl[0]["i"].(int)
		_, ok3 := ms["a"][0].(int)
		return fmt.Sprint(m3, mm, h.m, inner, named, sl, ms, ok, ok2, ok3)
	})
	run("10 headers: if, switch, for, and a labelled loop", func() string {
		m := map[string]map[string]any{"a": {}}
		n := 0
		if m["a"]["if"] = 1; len(m["a"]) == 1 {
			n++
		}
		switch m["a"]["sw"] = 2; len(m["a"]) {
		case 2:
			n++
		}
	loop:
		for m["a"]["for"] = 0; n < 5; m["a"]["post"] = n {
			n++
			if n > 100 {
				break loop
			}
		}
		_, ok := m["a"]["post"].(int)
		_, ok2 := m["a"]["if"].(int)
		return show(m["a"]) + fmt.Sprint(n, ok, ok2)
	})
	run("11 inside closures, defer, go and select", func() string {
		m := map[string]map[string]any{"a": {}}
		done := make(chan bool, 1)
		func() {
			defer func() { m["a"]["defer"] = 1 }()
			m["a"]["closure"] = 2
		}()
		go func() { m["a"]["go"] = 3; done <- true }()
		select {
		case <-done:
			m["a"]["select"] = 4
		}
		for i := range 2 {
			m["a"][fmt.Sprint("r", i)] = i
		}
		for k, v := range map[string]int{"k": 5} {
			m["a"][k] = v
		}
		_, ok := m["a"]["go"].(int)
		_, ok2 := m["a"]["r1"].(int)
		return show(m["a"]) + fmt.Sprint(ok, ok2)
	})
	run("12 values that are calls, receives, assertions, funcs", func() string {
		m := map[string]map[string]any{"a": {}}
		ch := make(chan int, 1)
		ch <- 6
		var x any = 7
		m["a"]["recv"] = <-ch
		m["a"]["assert"] = x.(int)
		m["a"]["call"] = fmt.Sprint(1, 2)
		m["a"]["err"] = errors.New("e")
		m["a"]["self"] = m["a"]["recv"]
		m["a"]["len"] = len(m)
		mf := map[string]map[string]func() int{"a": {}}
		mf["a"]["lit"] = func() int { return 1 }
		mf["a"]["nil"] = nil
		mc := map[string]map[string]chan int{"a": {}}
		mc["a"]["ch"] = ch
		mc["a"]["new"] = make(chan int)
		mx := map[string]map[string]map[string]int{"a": {}}
		mx["a"]["inner"] = map[string]int{"z": 1}
		mx["a"]["inner"]["y"] = 2
		a, _ := two()
		m["a"]["two"] = a
		return show(m["a"]) + fmt.Sprint(mf["a"]["lit"](), mf["a"]["nil"] == nil, len(mc["a"]), mx)
	})
	run("13 generic maps", func() string {
		m := map[string]map[string]any{"a": {}}
		put(m, "a", "g", 5)
		put2(m, "a", "h")
		ms := map[int]map[int]string{1: {}}
		put(ms, 1, 2, "two")
		_, ok := m["a"]["h"].(int)
		return show(m["a"]) + fmt.Sprint(ms, ok)
	})
	run("14 op-assign, inc and parallel forms beside it", func() string {
		m := map[string]map[string]int{"a": {"x": 1}}
		m["a"]["x"] += 2
		m["a"]["x"]++
		m["a"]["y"], m["a"]["z"] = 5, 6
		m["a"]["y"], m["a"]["z"] = m["a"]["z"], m["a"]["y"]
		m["a"]["w"] <<= 1
		ma := map[string]map[string]any{"a": {}}
		ma["a"]["p"], ma["a"]["q"] = 5, "s"
		_, ok := ma["a"]["p"].(int)
		return fmt.Sprint(m, ok)
	})
	run("15 string keys built from bytes, and key conversions", func() string {
		m := map[string]map[string]any{"ab": {}}
		b := []byte("ab")
		m[string(b)][string(b[:1])] = len(b)
		mk := map[N]map[any]any{1: {}}
		mk[1][2] = 3
		mk[1]["s"] = 's'
		mk[1][N(4)] = N(5)
		_, ok := mk[1][2]
		_, ok2 := mk[1][int32(2)]
		_, ok3 := mk[1][2].(int)
		return show(m["ab"]) + fmt.Sprint(len(mk[1]), ok, ok2, ok3, mk[1][N(4)])
	})
}

func put[K comparable, V any](m map[K]map[K]V, a, b K, v V) { m[a][b] = v }

func put2[K comparable](m map[K]map[K]any, a, b K) { m[a][b] = 11 }
