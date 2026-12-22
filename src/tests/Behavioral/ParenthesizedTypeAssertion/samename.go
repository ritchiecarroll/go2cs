package main

import "fmt"

type local struct{ n int }

func otherLocal() any {
	type local struct{ n int }
	return local{1}
}

func otherLocalPointer() any {
	type local struct{ n int }
	return &local{1}
}

// sameNames asserts to a type that prints like the value's own: the panic names both and says they come from different
// scopes.
func sameNames() {
	try := func(name string, f func()) {
		defer func() {
			err, ok := recover().(error)
			fmt.Println(name, ok, err)
		}()
		f()
	}

	v := otherLocal()
	try("value", func() { _ = v.(local) })
	try("pointer", func() { _ = otherLocalPointer().(*local) })
	try("other name", func() { _ = v.(point) })
	_, ok := v.(local)
	fmt.Println(ok)
}
