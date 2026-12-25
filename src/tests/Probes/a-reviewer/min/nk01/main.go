// Locals and parameters named like C# keywords.
package main

import "fmt"

func f(class, namespace, object, this, base, event, params, ref, out, in, is, as, lock, using int) int {
	return class + namespace + object + this + base + event + params + ref + out + in + is + as + lock + using
}

func g(checked, fixed, unsafe, volatile, yield, await, async, dynamic, value, get, set, record, init, where, when, global, partial string) string {
	return checked + fixed + unsafe + volatile + yield + await + async + dynamic + value + get + set + record + init + where + when + global + partial
}

func main() {
	nameof, typeof, sizeof, stackalloc, decimal, double, float, long, short, sbyte, uint2, ulong, ushort, char, void, null := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16
	operator, implicit, explicit, static, sealed, virtual, override, abstract, internal, public, private, protected, readonly, extern, enum, delegate := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16
	foreach, do, while, try, catch, finally, throw, bool2, nint, nuint, managed, unmanaged, scoped, file, required, with := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16
	not, and, or, on, by, from, let, join, into, orderby, ascending, descending, group, equals, add, remove := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16
	a := nameof + typeof + sizeof + stackalloc + decimal + double + float + long + short + sbyte + uint2 + ulong + ushort + char + void + null
	b := operator + implicit + explicit + static + sealed + virtual + override + abstract + internal + public + private + protected + readonly + extern + enum + delegate
	c := foreach + do + while + try + catch + finally + throw + bool2 + nint + nuint + managed + unmanaged + scoped + file + required + with
	d := not + and + or + on + by + from + let + join + into + orderby + ascending + descending + group + equals + add + remove
	for await := 0; await < 2; await++ {
		a += await
	}
	yield := func(value int) int { return value * 2 }
	fmt.Println(f(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14), g("a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q"), a, b, c, d, yield(4))
}
