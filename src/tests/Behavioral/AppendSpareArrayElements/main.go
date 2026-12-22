// The spare capacity append leaves behind holds zero elements, so a slice re-sliced into it has arrays of their full
// length there, as make's spare capacity does.
package main

import (
	"fmt"
	"slices"
)

type pair [2]int

type cell struct {
	at   [2]int
	name string
}

type board struct {
	cell
	rows [2][3]int
}

func spare() {
	s := append([][2]int{}, [2]int{1, 1}, [2]int{2, 2}, [2]int{3, 3})
	s = append(s, [2]int{4, 4})
	fmt.Println("spare", len(s), cap(s), s[:cap(s)])
	s = s[:cap(s)]
	s[5][1] = 9
	fmt.Println("write", s, len(s[4]))

	var one [][3]int
	for i := range 5 {
		one = append(one, [3]int{i})
	}
	fmt.Println("nil slice", cap(one), one[:cap(one)])
}

func growByReslice(s [][2]int) [][2]int {
	if len(s) < cap(s) {
		return s[:len(s)+1]
	}
	return append(s, [2]int{})
}

func reuse() {
	var s [][2]int
	for i := range 6 {
		s = growByReslice(s)
		s[len(s)-1][0] += i + 1
	}
	fmt.Println("reslice or append", s)
}

// A view of a spare element names the element append writes there later.
func intoSpare() {
	s := append([][2]int(nil), [2]int{1, 1}, [2]int{2, 2}, [2]int{3, 3})
	s = append(s, [2]int{4, 4})
	full := s[:cap(s)]
	view, p := full[4][:], &full[5]
	t := append(s, [2]int{5, 50}, [2]int{6, 60})
	fmt.Println("into spare", view, *p, t)
	view[0] = 55
	p[1] = 66
	fmt.Println("shared", t[4], t[5], full[4], full[5])
	v := [2]int{7, 7}
	u := append(s, v)
	v[0] = 70
	fmt.Println("argument kept", u[4], view, v)
	w := append(s[:4:4], [2]int{8, 8})
	w[0][0] = 80
	fmt.Println("detached", s[0], view, w[4], w[:cap(w)][5])
}

func fromMake() {
	s := make([][2]int, 2, 3)
	s[1][1] = 5
	s = append(s, [2]int{1, 1}, [2]int{2, 2})
	s = s[:cap(s)]
	s[len(s)-1][0] = 3
	fmt.Println("from make", len(s), s)
	e := make([][2]int, 0, 2)
	e = append(e, make([][2]int, 3)...)
	e[2][1] = 1
	e = e[:cap(e)]
	fmt.Println("zeros appended", len(e), e)
}

func structs() {
	var s []cell
	for i := range 5 {
		s = append(s, cell{[2]int{i, i}, "c"})
	}
	s = s[:cap(s)]
	s[len(s)-1].at[1] = 7
	fmt.Println("struct", len(s), s[4:])

	b := append([]board(nil), board{}, board{}, board{})
	b = append(b, board{})
	b = b[:cap(b)]
	b[len(b)-1].rows[1][2] = 4
	b[len(b)-1].at[0] = 3
	fmt.Println("embedded", len(b), b[len(b)-1])
}

func nested() {
	s := append([][2][3]int{}, [2][3]int{{1}, {2}}, [2][3]int{{3}, {4}}, [2][3]int{})
	s = append(s, [2][3]int{{5}})
	s = s[:cap(s)]
	s[len(s)-1][1][2] = 6
	fmt.Println("nested", len(s), s[3:])

	n := append([]pair(nil), pair{1}, pair{2}, pair{3})
	n = append(n, pair{4})
	n = n[:cap(n)]
	n[len(n)-1][1] = 5
	fmt.Println("named", len(n), n)

	z := append([][0]int(nil), [0]int{}, [0]int{})
	fmt.Println("empty", len(z), cap(z), z)
}

func library() {
	s := slices.Grow([][2]int{{1, 1}}, 4)
	s = s[:cap(s)]
	s[len(s)-1][0] = 2
	fmt.Println("grow", len(s), s)

	t := slices.Insert([][2]int{{1, 1}, {2, 2}}, 1, [2]int{8, 8}, [2]int{9, 9})
	fmt.Println("insert", len(t), t)
	t = t[:cap(t)]
	t[len(t)-1][1] = 7
	fmt.Println("insert spare", len(t), t)

	r := make([][2]int, 3, 6)
	r[0][0], r[2][0] = 1, 3
	tail := r[:4][3][:]
	r = slices.Insert(r, 1, [2]int{5, 5})
	tail[1] = 4
	fmt.Println("insert in place", r, r[:6])

	d := slices.Delete([][2]int{{1}, {2}, {3}}, 0, 2)
	d = d[:3]
	d[2][1] = 1
	fmt.Println("delete", d)

	c := slices.Concat([][2]int{{1}, {2}}, [][2]int{{3}})
	c = c[:cap(c)]
	fmt.Println("concat", len(c), len(c[len(c)-1]))

	g := slices.Grow([]cell(nil), 3)[:3]
	g[2].at[1] = 1
	fmt.Println("grow nil of struct", g)
}

func spread() {
	from := [][2]int{{1, 1}, {2, 2}, {3, 3}}
	s := append([][2]int{{0, 0}, {0, 1}}, from...)
	s = append(s, from[0])
	s = s[:cap(s)]
	s[2][0] = 100
	s[len(s)-1][1] = 5
	fmt.Println("spread", len(s), s, from)
	i := slices.Collect(slices.Values(from))
	i = i[:cap(i)]
	fmt.Println("collect", len(i), i)
}

func others() {
	a := append([]int(nil), 1, 2, 3)
	b := append([]string(nil), "a", "b", "c")
	c := append([]*[2]int(nil), nil, nil, nil)
	c = append(c, &[2]int{1, 2})
	d := append([][][2]int(nil), nil, [][2]int{{1}}, nil)
	fmt.Println("others", a[:cap(a)], len(b[:cap(b)]), c[:cap(c)][4:], d[:cap(d)])
}

func main() {
	spare()
	reuse()
	intoSpare()
	fromMake()
	structs()
	nested()
	library()
	spread()
	others()
}
