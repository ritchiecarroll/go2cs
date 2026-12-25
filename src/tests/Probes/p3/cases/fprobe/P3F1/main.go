// Review probe: other packages' types through names C# cannot spell as Go does.
package main

import (
	"fmt"
	"strings"

	"go2cs/P3F1/usea"
	"go2cs/P3F1/useb"
	"go2cs/P3F1/usec"
	"go2cs/P3F1/words"
)

type holder struct {
	name  string
	names []string
	at    words.Point
}

func id[T any](v T) T                { return v }
func first[T any](vs []T) T          { return vs[0] }
func keys[K comparable, V any](m map[K]V) int { return len(m) }

func main() {
	fmt.Println("01", usea.Run())
	fmt.Println("02", useb.Run())
	fmt.Println("03", usec.Run())

	name := words.Name(0)
	var other = words.Name(1)
	fmt.Println("04", id(name), id(words.Name(2)), first(words.Names()), strings.ToUpper(other))
	h := holder{words.Name(1), words.Names(), words.Origin()}
	h.names = append(h.names, name)
	fmt.Println("05", h)
	get := func() string { return words.Name(2) }
	gets := []func() string{get, func() string { n := words.Name(0); return n + n }}
	fmt.Println("06", gets[0](), gets[1]())
	w, p, err := words.Two()
	w += "!"
	p.X++
	fmt.Println("07", w, p, err)
	var s fmt.Stringer = words.Origin()
	var sp fmt.Stringer = words.At(1, 2)
	_, ok := any(words.Origin()).(fmt.Stringer)
	fmt.Println("08", s, sp, ok, words.Origin().String(), id(words.At(3, 4)).X)
	hid := words.Hidden(5)
	hs := []any{hid, words.Hidden(6)}
	fmt.Println("09", hid.N(), len(hs), id(hid).N(), fmt.Sprintf("%T %v", hid, hid))
	b := words.Both(3)
	b2 := words.Both(words.Origin())
	b.First++
	fmt.Println("10", b, b2.First, b2.Second, id(b).Second, fmt.Sprintf("%T", b2))
	t := words.Table()
	t["q"] = words.Origin()
	up := words.Upper()
	fmt.Println("11", len(t), keys(t), t["p"], up("a"), id(up)("b"))
	var all []string
	for v := range words.Queue() {
		all = append(all, v)
	}
	g := words.Grid()
	g[0][0].X = 9
	fmt.Println("12", all, g, words.Grid()[0][0], len(g))
	m := map[string]any{"n": words.Name(0), "p": words.Origin(), "l": words.Names()}
	switch v := m["p"].(type) {
	case words.Point:
		fmt.Println("13", v.Y, len(m))
	}
	ch := make(chan words.Point, 1)
	ch <- words.Origin()
	fmt.Println("14", <-ch)
}
