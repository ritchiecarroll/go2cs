// A plain program, no unsafe: a million interface conversions, type asserts, type switches and method calls, timed.
package main

import (
	"fmt"
	"time"
)

type valuer interface{ Val() int }
type named int

func (n named) Val() int { return int(n) & 3 }

type pt struct{ x, y int }

func (p *pt) Val() int { return p.x + p.y }

func classify(v any) int {
	switch x := v.(type) {
	case int:
		return x & 1
	case string:
		return len(x)
	case *pt:
		return x.x
	case valuer:
		return x.Val()
	}
	return 0
}

func main() {
	const n = 1000000
	p := &pt{1, 2}
	strs := [4]string{"a", "bb", "ccc", "dddd"}
	for round := 0; round < 3; round++ {
		sum := 0
		t := time.Now()
		for i := 0; i < n; i++ {
			var v any = i
			if x, ok := v.(int); ok {
				sum += x & 7
			}
		}
		d1 := time.Since(t)
		t = time.Now()
		for i := 0; i < n; i++ {
			var s valuer = named(i)
			sum += s.Val()
			var q valuer = p
			if r, ok := q.(*pt); ok {
				sum += r.y
			}
		}
		d2 := time.Since(t)
		t = time.Now()
		for i := 0; i < n; i++ {
			switch i & 3 {
			case 0:
				sum += classify(i)
			case 1:
				sum += classify(strs[i>>2&3])
			case 2:
				sum += classify(p)
			default:
				sum += classify(named(i))
			}
		}
		d3 := time.Since(t)
		t = time.Now()
		var boxed any = p
		for i := 0; i < n; i++ {
			if v, ok := boxed.(valuer); ok {
				sum += v.Val()
			}
			if boxed == any(p) {
				sum++
			}
		}
		d4 := time.Since(t)
		fmt.Println("sum", sum)
		println("TIME ms: convert+assert", d1.Milliseconds(), "to interface+call", d2.Milliseconds(), "type switch", d3.Milliseconds(), "assert to interface+compare", d4.Milliseconds())
	}
}
