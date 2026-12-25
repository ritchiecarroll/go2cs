// Common append and call lines, to read what the converter writes for them.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type item struct{ name string }

type bag struct {
	items []item
	names []string
}

func newItem(s string) item { return item{s} }

func (b *bag) add(s string) {
	b.items = append(b.items, newItem(s))
	b.names = append(b.names, strings.ToUpper(s))
}

func collect(words []string) ([]string, []int, []byte, map[string][]int) {
	var out []string
	var lens []int
	var buf []byte
	m := map[string][]int{}
	for i, w := range words {
		out = append(out, strings.ToUpper(w))
		out = append(out, fmt.Sprint(i))
		lens = append(lens, len(w))
		lens = append(lens, strings.Count(w, "a"))
		buf = append(buf, byte(i))
		buf = strconv.AppendInt(buf, int64(i), 10)
		buf = append(buf, w...)
		m[w] = append(m[w], strings.Index(w, "a"))
	}
	return out, lens, buf, m
}

func main() {
	b := &bag{}
	b.add("x")
	out, lens, buf, m := collect([]string{"ab", "ca"})
	fmt.Println(b.items, b.names, out, lens, string(buf), m)
	total := 0
	total += strings.Count("banana", "a")
	xs := []int{1, 2, 3}
	xs[len(xs)-1] = strings.Count("aa", "a")
	s := strings.Repeat("ab", 2) + strings.ToUpper("c")
	fmt.Println(total, xs, s, strings.Fields(" a b ")[len(xs)-2])
}
