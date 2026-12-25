package main

import "fmt"

type flag bool
type flagFns []func() flag
type pred func(int) flag
type preds []pred

func main() {
	a, b := 2, 3
	var fl flagFns
	fl = append(fl, func() flag { return a < b })
	fmt.Println(1, len(fl), fl[0]())
	fmt.Println(2, append(flagFns{}, func() flag { return a == b })[0]())
	p := append(flagFns{}, func() flag { return !(a < b) })
	fmt.Println(3, p[0]())
	var ps preds
	ps = append(ps, func(x int) flag { return x > a })
	fmt.Println(4, ps[0](5))
	var u []func() flag
	u = append(u, func() flag { return a < b })
	fmt.Println(5, u[0]())
	fl = append(fl, func() flag { return a < b && b > 0 }, func() flag { return flag(a > b) })
	fmt.Println(6, len(fl), fl[1](), fl[2]())
}
