package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

type Local int

type I interface{ M() int }

type T struct{ a int }

func (t T) M() int { return t.a }

type N int

func (n N) M() int { return int(n) }

type defd map[os.Signal]int

var pkgLevel = map[os.Signal]int{syscall.SIGINT: 2}

func main() {
	m := map[os.Signal]int{syscall.SIGTERM: 7}
	d := defd{syscall.SIGTERM: 7}
	n := map[string]map[os.Signal]int{"x": {syscall.SIGTERM: 7}}
	var s os.Signal = syscall.SIGTERM
	i := map[os.Signal]int{s: 1}
	fmt.Println(m[syscall.SIGTERM], d[syscall.SIGTERM], n["x"][syscall.SIGTERM], i[s], pkgLevel[syscall.SIGINT])

	local := map[I]string{T{1}: "t1", N(2): "n2"}
	fmt.Println(local[T{1}], local[N(2)], len(local))

	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cross := map[fmt.Stringer]int{tm: 9, time.Month(3): 3}
	fmt.Println(cross[tm], cross[time.March], len(cross))
}
