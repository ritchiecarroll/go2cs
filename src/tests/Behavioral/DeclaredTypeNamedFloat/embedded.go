package main

import (
	"fmt"
	"reflect"
)

// An embedded type whose name the converter maps elsewhere: `float`, a C# keyword Go has no type of, and `int` and `uint`
// (package-level types of a user's program). Read as Go's own float64, int and uint, the field had the wrong type, a
// silent fault where nothing but the type of the value told them apart, and the interface conversion had no adapter.

type real struct {
	float
	n int64
}

type realPtr struct{ *float }

type uint float64

func (u uint) Half() string { return fmt.Sprint("half ", float64(u)/2) }

type halver interface{ Half() string }

type counted struct {
	uint
	n int64
}

type countedPtr struct{ *uint }

func embedded() {
	r := real{float{1, 2}, 3}
	fmt.Printf("%T %v\n", r.float, r)
	fmt.Println(reflect.TypeOf(r).Field(0).Type, reflect.TypeOf(realPtr{}).Field(0).Type)

	var s fmt.Stringer = r.float
	fmt.Println(s, r.String(), realPtr{&r.float}.String())
	r.normalize()
	fmt.Println(r.fracBits)

	c := counted{1.5, 1}
	c.uint = 7
	fmt.Printf("%T %v\n", c.uint, c)
	fmt.Println(reflect.TypeOf(c).Field(0).Type, reflect.TypeOf(countedPtr{}).Field(0).Type)

	_, ok := any(c.uint).(uint)
	var h halver = c.uint
	fmt.Println(ok, h.Half(), halver(c).Half(), halver(countedPtr{&c.uint}).Half())

	switch v := any(c.uint).(type) {
	case float64:
		fmt.Println("float64", v)
	case uint:
		fmt.Println("uint", v)
	}
}

// The same two types declared in a function, over numbers.
func embeddedLocal() {
	type float float64
	type real struct {
		float
		n int64
	}

	r := real{1.5, 1}
	r.float += 2
	_, ok := any(r.float).(float)
	fmt.Printf("%T %v %v\n", r.float, r, ok)
	fmt.Println(reflect.TypeOf(r).Field(0).Type)
}
