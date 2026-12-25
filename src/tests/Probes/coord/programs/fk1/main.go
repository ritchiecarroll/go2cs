package main

import (
	"fmt"
	"time"
)

type Level int32

type Bits uint8

type rec struct {
	n int
	l Level
	d time.Duration
}

const (
	third = 6 / 2.0
	kilo  = 1e3
	half  = 0.5
	big   = 2.5e9
)

func f(n int) int { return n + 1 }

func g(l Level, ns ...int64) string { return fmt.Sprint(l, ns) }

func r1() int { return 4.0 / 2 }

func r2() (int, Level) { return 6 / 2.0, half * 4 }

func r3() uint8 { return third }

func gen[T int | int64](v T) T { return v + 4.0/2 }

func main() {
	var a int = 6 / 2.0
	var b Level = 4.0 / 2
	var c uint8 = 1.5 * 2
	var d time.Duration = half * 4
	e := []int{4.0 / 2, 2: kilo * 2}
	fmt.Println(a, b, c, d, e, len(e))
	fmt.Println(f(4.0/2), f(third), f(kilo*3), f((6 / 3.0)), f(-(4.0 / 2)))
	fmt.Println(g(4.0/2, 1.5*2, kilo), g(half*2))
	fmt.Println(r1())
	fmt.Println(r2())
	fmt.Println(r3())
	s := make([]int, 4.0/2, half*8)
	fmt.Println(len(s), cap(s), e[2.0/2], e[4.0/2:], [third]int{})
	x := rec{n: 9 / 3.0, l: half * 6, d: kilo * time.Millisecond}
	x.n = 8 / 2.0
	x.n += 4.0 / 2
	x.l -= half * 2
	fmt.Println(x)
	switch a {
	case 6 / 2.0:
		fmt.Println("case")
	}
	if a == 6/2.0 && b < 9/3.0 {
		fmt.Println("compare")
	}
	m := map[int]Level{4.0 / 2: half * 2}
	m[third] = 1.5 * 4
	fmt.Println(m, m[2.0])
	time.Sleep(half * 2 * time.Millisecond)
	fmt.Println(half*2*time.Second, time.Duration(1.5*4), 2.5*2*time.Minute)
	c1 := make(chan int, 1)
	c1 <- 4.0 / 2
	fmt.Println(<-c1, 1<<(4.0/2), a<<(half*4), int64(big), uint32(big))
	fmt.Println(gen(1), gen[int64](4.0/2))
	var u Bits = 0xF0 / 2.0
	u |= 2.0 / 2
	var p, q int = 4.0 / 2, kilo / 10
	p, q = q, 9/3.0
	fmt.Println(u, p, q, any(4.0/2), any(int(4.0/2)), int('a')+4.0/2)
	fn := func() int { return half * 10 }
	fmt.Println(fn(), func(n int) int { return n }(4.0/2))
	for i := 4.0 / 4; i < 3; i++ {
		fmt.Print(i, " ")
	}
	for i := 0; i < 6/2.0; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()
}
