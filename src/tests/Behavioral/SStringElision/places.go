// The places where a conversion is no local: a map key, a range, a comparison, a switch tag and a concatenation. Each reads
// the bytes where it stands and is done with them, so a view does there. The last function has the ways to ask for a copy.
package main

import (
	"fmt"
	"strings"
)

func places() {
	maps()
	ranges()
	compares()
	switches()
	concats()
	copies()
}

func (r *reader) yes() bool  { r.buf[0] = 'X'; return true }
func two(a bool, _ int) bool { return a }
func owt(_ int, a bool) bool { return a }

// map: lookup, comma ok, store, delete, a key that is kept
func maps() {
	r := &reader{[]byte("fig")}
	m := map[string]int{"fig": 1, "Xig": 2}
	fmt.Println("map lookup", m[string(r.buf)], m[string(r.buf)]+r.zero())
	r = &reader{[]byte("fig")}
	v, ok := m[string(r.buf)]
	r.next()
	fmt.Println("map ok", v, ok)
	r = &reader{[]byte("fig")}
	n := map[string]int{}
	n[string(r.buf)] = 5
	r.next()
	fmt.Println("map store", n["fig"], n["Xig"])
	r = &reader{[]byte("fig")}
	n[string(r.buf)] += 1 + r.zero()
	fmt.Println("map op", n["fig"], n["Xig"])
	r = &reader{[]byte("fig")}
	type key struct {
		s string
		n int
	}
	k := map[key]int{{"fig", 1}: 7}
	fmt.Println("map struct key", k[key{string(r.buf), 1}])
	r = &reader{[]byte("fig")}
	l := []string{string(r.buf)}
	a := [1]string{string(r.buf)}
	e := any(string(r.buf))
	t := key{string(r.buf), 2}
	r.next()
	fmt.Println("kept", l, a, e, t, l[0] == "fig", a[0] == "fig", e == "fig")
}

// range over string(b), the body writes
func ranges() {
	r := &reader{[]byte("fig")}
	r.buf = []byte("aéz")
	b := r.buf
	for i, c := range string(b) {
		b[len(b)-1] = 'Y'
		fmt.Print(i, string(c), " ")
	}
	fmt.Println()
	b = []byte("abc")
	for i := range string(b) {
		b[2] = 0xff
		fmt.Print(i, " ")
	}
	for i, c := range []byte(string(b)) {
		b[1] = 'Q'
		fmt.Print(i, c, " ")
	}
	s := "abc"
	for i, c := range []byte(s) {
		fmt.Print(i, c, " ")
	}
	fmt.Println()
}

// comparison in place, writers around it
func compares() {
	r := &reader{[]byte("fig")}
	fmt.Println("cmp then call", string(r.buf) == "fig", r.zero())
	r = &reader{[]byte("fig")}
	fmt.Println("call then cmp", r.zero(), string(r.buf) == "fig")
	r = &reader{[]byte("fig")}
	fmt.Println("two", two(string(r.buf) == "fig", r.zero()))
	r = &reader{[]byte("fig")}
	fmt.Println("owt", owt(r.zero(), string(r.buf) == "fig"))
	r = &reader{[]byte("fig")}
	fmt.Println("and", string(r.buf) == "fig" && r.yes() && string(r.buf) == "Xig")
	r = &reader{[]byte("fig")}
	fmt.Println("operand", string(r.buf) == r.changed())
	r = &reader{[]byte("fig")}
	fmt.Println("operand left", r.changed() == string(r.buf))
	r = &reader{[]byte("fig")}
	c := []byte("fig")
	fmt.Println("operand conv", string(r.buf) == string(c[r.zero():]))
	r = &reader{[]byte("fig")}
	fmt.Println("operand conv left", string(c[r.zero():]) == string(r.buf))
	r = &reader{[]byte("fig")}
	x, y := string(r.buf) == "fig", r.zero()
	fmt.Println("tuple", x, y)
	r = &reader{[]byte("fig")}
	y, x = r.zero(), string(r.buf) == "fig"
	fmt.Println("tuple2", x, y)
}

// switch: a clause writes and falls through
func switches() {
	r := &reader{[]byte("fig")}
	switch string(r.buf) {
	case "zzz":
		fmt.Println("no")
	case "fig":
		r.next()
		fmt.Print("fig ")
		fallthrough
	case "other":
		fmt.Print("other ")
	case "Xig":
		fmt.Print("wrong ")
	default:
		fmt.Print("default ")
	}
	r = &reader{[]byte("fig")}
	s := string(r.buf)
	switch s {
	case "fig":
		r.next()
		fmt.Println("local fig", s == "fig", s)
	case "Xig":
		fmt.Println("wrong")
	}
	r = &reader{[]byte("fig")}
	switch a := r.buf; string(a) + "!" {
	case "fig!":
		fmt.Println("concat tag")
	}
}

// concatenation
func concats() {
	r := &reader{[]byte("fig")}
	fmt.Println("concat call", string(r.buf)+r.changed())
	r = &reader{[]byte("fig")}
	fmt.Println("concat three", string(r.buf)+"-"+r.changed())
	r = &reader{[]byte("fig")}
	s := string(r.buf) + "-"
	r.next()
	fmt.Println("concat kept", s)
	r = &reader{[]byte("fig")}
	s = string(r.buf) + ""
	r.next()
	fmt.Println("concat empty", s)
	r = &reader{[]byte("fig")}
	s = "" + string(r.buf)
	r.next()
	fmt.Println("concat empty left", s, s == "fig")
	r = &reader{[]byte("fig")}
	t := "a"
	t += string(r.buf)
	r.next()
	fmt.Println("concat assign", t)
}

func copies() {
	r := &reader{[]byte("fig")}
	b := r.buf
	s := strings.Clone(string(b))
	r.next()
	fmt.Println("Clone", s == "fig")
	r = &reader{[]byte("fig")}
	b = r.buf
	t := "" + string(b)
	r.next()
	fmt.Println("empty +", t == "fig")
	r = &reader{[]byte("fig")}
	d := r.buf
	u := strings.Clone(string(d))
	v := "" + string(d)
	var w string = string(d)
	var z = string(d)
	r.next()
	fmt.Println("unwritten name", u == "fig", v == "fig", w == "fig", z == "fig")
}
