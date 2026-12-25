package main

import "fmt"

type T struct{ a [2]int }
type Row [2]int
type F func() int

func main() {
	try := func(n string, f func() any) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println(n, "PANIC", r)
			}
		}()
		fmt.Println(n, f())
	}
	a := [2]int{1, 2}
	try("01", func() any { s := [][2]int{2: a}; return s })
	try("02", func() any { s := [][2]int{2: {1, 2}}; return s })
	try("03", func() any { s := []T{2: {a}}; return s })
	try("04", func() any { s := []Row{2: {1}}; return s })
	try("05", func() any { s := [][2]string{1: {"a"}}; return fmt.Sprintf("%q", s) })
	try("06", func() any { s := [3][2]int{2: a}; return s })
	try("07", func() any { s := []string{2: "x"}; return fmt.Sprintf("%q", s) })
	try("08", func() any { s := []*[2]int{1: &a}; return s[0] == nil })
	try("09", func() any { s := []map[string]int{1: {}}; return s[0] == nil })
	try("10", func() any { s := [][2][2]int{1: {}}; return s })
	try("11", func() any { s := []struct{ a [2]int }{1: {a}}; return s })
	try("12", func() any { s := [][]int{1: {1}}; return s[0] == nil })
	const (
		A = iota
		B
		C
	)
	try("13", func() any { s := [][2]int{0: {1, 2}, 2: {3, 4}}; s[B][1] = 9; return s })
	try("14", func() any { s := []any{1: 1}; return s })
	try("15", func() any { s := [...][2]int{2: {3, 4}}; s[B][1] = 9; return s })
	try("16", func() any { s := [][2]int{0: {1, 2}, 2: {3, 4}}; for i := range s { s[i][0]++ }; return s })
	try("17", func() any { s := [][2]int{0: {1, 2}, 2: {3, 4}}; return s[B] == [2]int{} })
	try("18", func() any { s := make([][2]int, 1, 3); s = s[:3]; s[2][1] = 4; return s })
	try("19", func() any { s := append([][2]int(nil), a, a, a); s = s[:cap(s)]; return len(s[len(s)-1]) })
	try("20", func() any { var s [][2]int; s = append(s, a); s = append(s, a); s = append(s, a); s = s[:4]; s[3][0] = 1; return s })
	try("21", func() any { var s []T; s = append(s, T{}, T{}, T{}, T{}, T{}); s = append(s, T{}); s = s[:cap(s)]; s[len(s)-1].a[1] = 1; return s[len(s)-1] })
	try("22", func() any { var x [4]T; x[3].a[1] = 1; m := map[int]T{}; return []any{x, m[1], len(m[0].a)} })
	try("23", func() any { c := make(chan T, 1); close(c); v := <-c; return v })
	try("24", func() any { c := make(chan [2]int); close(c); v, ok := <-c; return []any{v, ok} })
	try("25", func() any { v, ok := any(1).([2]int); return []any{v, ok} })
	try("26", func() any { v, ok := map[string][2]int{}["a"]; return []any{v, ok} })
	try("27", func() any { p := new([2][2]int); p[1][1] = 1; return *p })
	try("28", func() any { p := new(T); p.a[1] = 1; return *p })
	try("29", func() any { s := []*T{{}, {a}}; s[0].a[0] = 1; return *s[0] })
	try("30", func() any { m := map[string]T{"a": {}}; return m })
	try("31", func() any { var x struct{ t [2]struct{ u [2]T } }; x.t[1].u[1].a[1] = 1; return x })
}
