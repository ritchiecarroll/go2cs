package main

import "fmt"

const c = 5

func f(xs ...any) []any { return xs }

func main() {
	m := map[string]map[any][]any{"a": {}, "b": {}, "c": {}, "d": {}, "e": {}, "f": {}, "g": {}}
	m["a"][c<<2] = append(m["a"][1<<3], 1)
	m["b"][c<<2] = f(1)
	m["c"][c<<2] = nil
	m["d"][5<<2] = append(m["d"][3], 1)
	m["e"][c<<2] = append([]any{}, 1)
	m["f"][c+2] = append(m["f"][3], 1)
	m["g"][c<<2] = append(m["g"][c<<2], 1)
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		for x := range m[k] {
			fmt.Printf("%s %T %v\n", k, x, x)
		}
	}
	o := map[any][]any{}
	o[c<<2] = append(o[1], 1)
	o[c<<3] = append(o[c<<3], 1)
	for x := range o {
		fmt.Printf("%T ", x)
	}
	fmt.Println()
	var v any = []any{c << 2, append([]any{c << 2}, c<<1)}
	fmt.Println(v)
}
