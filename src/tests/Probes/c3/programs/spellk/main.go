package main

import "fmt"

type Alias = int
type row struct{ A any }

func has[T any](v any) bool { _, ok := v.(T); return ok }

func kind(v any) string {
	switch v.(type) {
	case []struct{ A any }:
		return "slice"
	}
	return "other"
}

func main() {
	fmt.Println("plain", has[struct{ A any }](struct{ A interface{} }{1}))
	fmt.Println("slice", has[[]struct{ A any }]([]struct{ A interface{} }{}), kind([]struct{ A interface{} }{}))
	fmt.Println("pointer", has[*struct{ A any }](&struct{ A interface{} }{}))
	fmt.Println("map", has[map[string]struct{ A any }](map[string]struct{ A interface{} }{}))
	fmt.Println("chan", has[chan struct{ A any }](make(chan struct{ A interface{} })))
	fmt.Println("byte", has[[]struct{ B uint8 }]([]struct{ B byte }{}))
	fmt.Println("rune", has[[]struct{ R int32 }]([]struct{ R rune }{}))
	fmt.Println("alias", has[[]struct{ N int }]([]struct{ N Alias }{}))
	fmt.Println("iface", has[[]interface{ M(any) }]([]interface{ M(interface{}) }{}))
	fmt.Println("named", has[[]row]([]row{}), has[row](row{}))
}
