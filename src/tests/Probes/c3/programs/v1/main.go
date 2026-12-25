package main

import (
	"fmt"
	"slices"
)

type T struct {
	a [2]int
	n int
}
type Row [2]int

func grow(s [][2]int) [][2]int {
	if len(s) < cap(s) {
		return s[:len(s)+1]
	}
	return append(s, [2]int{})
}

func main() {
	try := func(n string, f func() any) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(n, "PANIC", r)
			}
		}()
		fmt.Println(n, f())
	}
	try("01", func() any { var s [][2]int; for range 5 { s = grow(s); s[len(s)-1][0]++ }; return s })
	try("02", func() any { var s []T; for range 5 { s = append(s, T{}) }; s = s[:6]; s[5].a[0] = 1; return s[5] })
	try("03", func() any { s := make([][2]int, 0, 4); s = s[:2]; s[1][0] = 1; return s })
	try("04", func() any { s := slices.Grow([][2]int(nil), 4); s = s[:2]; s[1][0] = 1; return s })
	try("05", func() any { s := make([]T, 0, 4); s = s[:2]; s[1].a[0] = 1; return s })
	try("06", func() any { s := append([][2]int{{1}}, make([][2]int, 3)...); s[3][1] = 1; return s })
	try("07", func() any { s := append([]Row(nil), Row{}, Row{}, Row{}); s = append(s, Row{}); s = s[:5]; s[4][1] = 1; return s })
	try("08", func() any { s := append([]string(nil), "a", "b", "c"); s = s[:cap(s)]; return s[len(s)-1] == "" })
	try("09", func() any { s := append([]map[int]int(nil), nil, nil, nil); s = s[:cap(s)]; return s[len(s)-1] == nil })
	try("10", func() any { s := make([][2]int, 3); s = slices.Delete(s, 0, 2); s = s[:3]; s[2][1] = 1; return s })
	try("11", func() any { s := make([]T, 3); clear(s); s[1].a[1] = 1; return s })
	try("12", func() any { s := make([][3][2]int, 2); s[1][2][1] = 1; return s })
	try("13", func() any { s := make([][][2]int, 2); s[1] = make([][2]int, 1); s[1][0][0] = 1; return s })
	try("14", func() any { m := map[int]*T{}; m[0] = &T{}; m[0].a[1]++; return *m[0] })
	try("15", func() any { m := map[int][2]int{}; a := m[1]; a[0]++; m[1] = a; return m })
	try("16", func() any { m := map[int]T{}; a := m[1]; a.a[0]++; m[1] = a; return m })
	try("17", func() any { s := [][2]int{{1, 1}, {2, 2}}; s = slices.Insert(s, 1, [2]int{}); s[1][0] = 5; return s })
	try("18", func() any { var p *T = new(T); *p = T{n: 1}; p.a[0] = 1; return *p })
	try("19", func() any { x := []T{{n: 1}, {n: 2}}; x[1].a[1] = 3; return x })
	try("20", func() any { x := [2]T{{n: 1}}; x[1].a[1] = 3; x[0].a[1] = 4; return x })
	try("21", func() any { x := map[string]T{"a": {n: 1}}; return x["a"].a })
	try("22", func() any { x := struct{ T; b [2]T }{b: [2]T{1: {n: 3}}}; x.b[1].a[0] = 1; x.a[1] = 2; return x })
	try("23", func() any { x := []*T{{n: 1}}; x[0].a[0] = 1; return *x[0] })
	try("24", func() any { var i struct{ x, y [2]int }; i.y[1] = 1; j := i; j = struct{ x, y [2]int }{}; return []any{i, j} })
}
