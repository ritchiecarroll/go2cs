package main

import "fmt"

func helper() any { return recover() }

func viaHelper() (r string) {
	defer func() {
		if v := recover(); v != nil {
			r = fmt.Sprint("outer got ", v)
		}
	}()
	defer func() {
		if v := helper(); v != nil {
			r = fmt.Sprint("helper got ", v)
		}
	}()
	panic("one")
}

func direct() (r string) {
	defer func() { r = fmt.Sprint("direct got ", helper2(recover())) }()
	panic("two")
}

func helper2(v any) any { return v }

func nested() (r string) {
	defer func() { r += fmt.Sprint(" outer ", recover()) }()
	defer func() {
		func() { r += fmt.Sprint("lit ", recover()) }()
	}()
	panic("three")
}

func logPanic(name string) {
	if v := recover(); v != nil {
		fmt.Println(name, v)
	}
}

func wrapped() (r string) {
	defer func() { r = fmt.Sprint("outer ", recover()) }()
	defer func() { logPanic("wrapped") }()
	panic("four")
}

func main() {
	fmt.Println(viaHelper())
	fmt.Println(direct())
	fmt.Println(nested())
	fmt.Println(wrapped())
}
