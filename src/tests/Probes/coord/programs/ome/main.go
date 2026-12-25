package main

import "fmt"

type Dint int
type Duint uint

const big Dint = 1 << 62
const ubig Duint = 1 << 63

func main() {
	a := []any{big * 1, big | 1, big, -big, big + 1, 1 + big, big >> 1, big &^ 1, ^big, Dint(1) << 40, Dint(1)<<40 + 1, Dint(5000000000), ubig, ubig | 1, ubig >> 1, Duint(1)<<40 + 3, big / 3, big % 7}
	for i, v := range a {
		fmt.Printf("%d %T:%v\n", i, v, v)
	}
	switch v := any(big - 5).(type) {
	case Dint:
		fmt.Println("Dint", v)
	case int:
		fmt.Println("int", v)
	}
	m := map[any]string{big + 1: "found"}
	fmt.Printf("%q %q\n", m[big+1], m[Dint(1<<62+1)])
	fmt.Printf("%T\n", big+1)
	var e any = big + 1
	_, ok := e.(Dint)
	fmt.Println(ok)
}
