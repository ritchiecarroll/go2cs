package main

import "fmt"

var first any = &struct{ A int }{0}

func shared() bool {
	_, ok := first.(*struct{ A int })
	_, ok2 := any([]struct{ A int }{}).([]struct{ A int })
	return ok && ok2
}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func mix() {
	type local struct{ A int }
	var x local = struct{ A int }{1}
	u := struct{ A int }{2}
	x = u
	u = x
	var s []local
	s = append(s, struct{ A int }{3}, u)
	m := map[string]local{"k": struct{ A int }{4}}
	m["u"] = u
	ch := make(chan local, 1)
	ch <- struct{ A int }{5}
	take := func(v local) local { return struct{ A int }{v.A + 1} }
	back := func(v struct{ A int }) struct{ A int } { return local{v.A + 1} }
	fmt.Printf("%T %T %v %v %v %v\n", x, u, x == u, x == struct{ A int }{2}, s, m)
	fmt.Printf("%T %T %T %v %v\n", <-ch, take(u), back(x), isAnon(x), isAnon(u))
	var a any = x
	switch v := a.(type) {
	case struct{ A int }:
		fmt.Println("unnamed", v.A)
	case local:
		fmt.Println("local", v.A)
	}
	p := &u
	q := (*local)(p)
	q.A = 9
	fmt.Printf("%T %T %v %v\n", p, q, u.A, isAnon(*q))
}

func after() {
	v := struct{ A int }{6}
	p := &struct{ A int }{7}
	s := []struct{ A int }{{8}}
	fmt.Printf("%T %v %T %T\n", v, isAnon(v), p, s)
}

func main() {
	fmt.Println(shared())
	mix()
	after()
}
