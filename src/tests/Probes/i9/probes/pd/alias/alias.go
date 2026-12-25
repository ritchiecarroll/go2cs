package alias

import "fmt"

type Exception = error
type Func = func(int) int
type Action = func(string)
type Object = any
type String = string
type Task = struct{ N int }
type Type = map[string]Func

func Do(f Func, a Action, o Object) (e Exception) {
	defer func() {
		if r := recover(); r != nil {
			e = fmt.Errorf("alias %v", r)
		}
	}()
	a(String(fmt.Sprint(f(2), o)))
	g := func() {}
	g()
	return nil
}

func Run() {
	fmt.Println(Do(func(i int) int { return i * 2 }, func(s string) { fmt.Println("a", s) }, Task{3}))
	fmt.Println(Do(nil, nil, nil))
	fmt.Println(Type{"x": func(i int) int { return i + 1 }}["x"](1))
}
