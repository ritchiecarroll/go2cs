package main

import "fmt"

func helper() any { return recover() }

func viaHelper() (res string) {
	defer func() {
		r := recover()
		res = fmt.Sprint("outer:", r)
	}()
	defer func() {
		// recover not called directly by the deferred function: returns nil
		r := helper()
		fmt.Println("helper got", r)
	}()
	panic("p")
}

func directDeferRecover() (res string) {
	defer func() { res = fmt.Sprint("outer2:", recover()) }()
	defer recover() // deferred directly: does not stop the panic (recover called by runtime, not deferred func)
	panic("q")
}

func nestedClosure() (res string) {
	defer func() {
		func() {
			// recover inside a nested call of the deferred function: nil
			fmt.Println("nested got", recover())
		}()
		res = fmt.Sprint("then:", recover())
	}()
	panic("r")
}

func main() {
	fmt.Println(viaHelper())
	fmt.Println(directDeferRecover())
	fmt.Println(nestedClosure())
	// panic escaping main: exit code 2 and stderr; print something first
	defer fmt.Println("deferred in main runs")
	var p *struct{ x int }
	fmt.Println("about to deref")
	fmt.Println(p.x)
}
