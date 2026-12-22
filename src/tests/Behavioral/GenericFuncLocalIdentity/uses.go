package main

import (
	"fmt"
	"sort"
)

// mix uses one such type through an alias, in other local types, in an anonymous struct, a map key and a channel.
func mix[T any](v T) []any {
	type key struct{ n int }
	type alias = key
	type tees = []T
	type ptr = *key
	type keys []key
	type table map[key]string
	type visit func(key) bool
	type seen interface{ Seen(key) bool }

	anon := struct {
		k key
		n int
	}{key{1}, 2}
	list := []key{{3}, {1}, {2}}
	byKey := map[key]int{{1}: 1, {2}: 2}
	t := table{{1}: "one"}
	sort.Slice(list, func(i, j int) bool { return list[i].n < list[j].n })
	var f visit = func(k key) bool { return k == (alias{1}) }
	ptrs := []*key{&list[0], {9}}
	var iface seen
	pick := func(k key) (r struct{ k key }) { r.k = k; return }
	arr := [...]key{{5}, {6}}
	ch := make(chan key, 2)
	ch <- key{7}
	ch <- alias{8}
	close(ch)
	sum := 0
	for k := range ch {
		sum += k.n
	}
	tt := tees{v, v}
	var pk ptr = &key{3}
	tt = append(tt, tees(nil)...)
	var x any = keys(list)
	_, isKeys := x.(keys)
	_, isSlice := x.([]key)
	return []any{anon.k, anon.n, len(list), list[0], byKey[key{2}], t[alias{1}], f(key{1}), f(list[1]), ptrs[1].n, iface == nil,
		pick(key{4}).k == key{4}, arr[1], len(arr), sum, isKeys, isSlice, anon, new(alias).n, key{1} == alias{1}, len(tt), pk.n}
}

type op[T any] struct{ run func(T) string }

func (o op[T]) all(vs ...T) (out []string) {
	type result struct {
		text string
		err  error
	}
	results := make([]result, 0, len(vs))
	work := func(v T) (res result) {
		defer func() {
			if r := recover(); r != nil {
				res = result{err: fmt.Errorf("failed: %v", r)}
			}
		}()
		return result{text: o.run(v)}
	}
	for _, v := range vs {
		results = append(results, work(v))
	}
	for i := range results {
		if r := &results[i]; r.err != nil {
			out = append(out, r.err.Error())
		} else {
			out = append(out, r.text)
		}
	}
	return
}

func usesMain() {
	fmt.Println(mix(1)...)
	fmt.Println(mix("a")[0] == mix("b")[0], mix("a")[0] == mix(1)[0], mix("a")[16] == mix("a")[16], mix("a")[16] == mix(1)[16])
	fmt.Printf("%T %T\n", mix(1)[0], mix("a")[16])
	fmt.Println(op[int]{func(i int) string { return fmt.Sprint(10 / i) }}.all(1, 0, 5))
}
