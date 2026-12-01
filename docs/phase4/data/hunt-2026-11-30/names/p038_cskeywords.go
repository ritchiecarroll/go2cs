package main

import "fmt"

type object struct{ base, this int }

func (o object) params(ref, out int) int { return o.base + o.this + ref + out }

func lock(event int) int { return event * 2 }

func main() {
	checked := 1
	unchecked := 2
	sizeof := 3
	typeof := 4
	namespace := 5
	using := 6
	class := 7
	static := 8
	void := 9
	public := 10
	is, as := 11, 12
	decimal, double, float := 13, 14.0, 15.0
	value, yield, await, async := 16, 17, 18, 19
	o := object{base: 1, this: 2}
	fmt.Println(checked, unchecked, sizeof, typeof, namespace, using, class, static, void, public, is, as)
	fmt.Println(decimal, double, float, value, yield, await, async)
	fmt.Println(o.params(3, 4), lock(5))
	var operator, implicit, explicit, sealed, virtual, override = 1, 2, 3, 4, 5, 6
	fmt.Println(operator + implicit + explicit + sealed + virtual + override)
	var stackalloc, fixed, unsafe, volatile, extern, internal = 1, 2, 3, 4, 5, 6
	fmt.Println(stackalloc, fixed, unsafe, volatile, extern, internal)
}
