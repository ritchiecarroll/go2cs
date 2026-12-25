package main

import "fmt"

var pre = any(raw()).([]struct{ N int })[0].N

func gen[T any](v any) (any, bool) {
	switch x := v.(type) {
	case map[string]T:
		return x["a"], true
	}
	return nil, false
}
func mk[T any](t T) any  { return []struct{ V T }{{t}} }
func mkm[T any](t T) any { return map[string]struct{ V T }{"a": {t}} }
func raw() any           { return []struct{ N int }{{5}} }

type emb struct{ A int }

func e1() any {
	return []struct {
		emb
		B [2]int
	}{{emb{1}, [2]int{2, 3}}}
}
func e2() any {
	return map[string]struct {
		P *emb
		F func() int
	}{"a": {&emb{4}, func() int { return 5 }}}
}

func main() {
	fmt.Println(pre)
	fmt.Println(gen[int](mk(1)))
	fmt.Println(gen[string](mkm("s")))
	fmt.Println(gen[int](map[string]int{"a": 3}))
	x := e1().([]struct {
		emb
		B [2]int
	})
	y := x[0]
	y.B[0] = 9
	fmt.Println(x, y, x[0].A)
	z, ok := e2().(map[string]struct {
		P *emb
		F func() int
	})
	fmt.Println(z["a"].P.A, z["a"].F(), ok)
	for range 2 {
		func() {
			var local any = []struct{ Q string }{{"q"}}
			switch v := (local).(type) {
			case ([]struct{ Q string }):
				fmt.Println(v[0].Q)
			}
		}()
	}
	if v, ok := any(map[string]struct{}{}).(map[string]struct{}); ok {
		fmt.Println(len(v))
	}
	if v, ok := any([]any{1}).([]interface{}); ok {
		fmt.Println(v)
	}
	_ = any([]struct{ E error }{}).([]struct{ E error })
	fmt.Println(any([]struct{ E error }{}).([]struct{ E error }) == nil)
}
