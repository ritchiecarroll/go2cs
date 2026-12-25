package main

import "fmt"

func not(n string) {
	if v := recover(); v != nil {
		fmt.Println(n, "spurious", v)
	}
}
func must(n string, x any) { not(n + " sub"); fmt.Println(n, recover() == x, recover()) }

func t1() {
	defer must("t1a", 1)
	defer func() { defer must("t1b", 2); panic(2) }()
	panic(1)
}
func t2() {
	defer not("t2")
	defer func() { v := recover(); defer must("t2b", 3); fmt.Println(v); panic(3) }()
	panic(2)
}
func t4() { defer not("t4"); defer func() { recover() }(); panic(4) }
func t5() { defer not("t5"); defer func() { defer recover() }(); panic(5) }
func t6() {
	defer not("t6")
	defer func() { defer recover(); defer must("t6b", 3); panic(3) }()
	panic(2)
}
func t7() {
	defer must("t7", 2)
	defer func() { defer must("t7b", 3); defer recover(); panic(3) }()
	panic(2)
}
func t8() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("got %v", r)
		}
	}()
	defer func() { cleanup() }()
	panic(8)
}
func cleanup() { defer func() { fmt.Println("cleanup sees", recover()) }() }

func run(n string, f func()) {
	defer func() { fmt.Println(n, "left", recover()) }()
	f()
}
func main() {
	run("t1", t1)
	run("t2", t2)
	run("t4", t4)
	run("t5", t5)
	run("t6", t6)
	run("t7", t7)
	run("t8", func() { fmt.Println(t8()) })
}
