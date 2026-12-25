package main

import "fmt"

func ask(v any) bool { _, ok := v.([]struct{ N int }); return ok }

func askIface(v any) bool { _, ok := v.([]interface{ Name() string }); return ok }

func askMap(v any) string {
	switch x := v.(type) {
	case map[string]struct{ M int }:
		return fmt.Sprint("map ", x["a"].M)
	}
	return "no"
}

type n1 string

func (n n1) Name() string { return string(n) }

func main() {
	fmt.Println(ask(MkAny()), ask(Mk()), ask(mk()), ask(Data), ask(data), ask([]struct{ N int }{}))
	fmt.Println(askIface(MkIface()), askIface(MkIfaces()))
	fmt.Println(askMap(Table), askMap(map[string]struct{ M int }{"a": {2}}), askMap(MkT()), askMap(5))
}
