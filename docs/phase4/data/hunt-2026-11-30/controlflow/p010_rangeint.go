package main

import "fmt"

type myInt int8

func main() {
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()
	for range 2 {
		fmt.Print("x ")
	}
	fmt.Println()
	for i := range 0 {
		fmt.Println("never", i)
	}
	for i := range -2 {
		fmt.Println("never neg", i)
	}
	var u uint8 = 3
	for i := range u {
		fmt.Printf("%T %v ", i, i)
	}
	fmt.Println()
	var m myInt = 2
	for i := range m {
		fmt.Printf("%T %v ", i, i)
	}
	fmt.Println()
	// range expression evaluated once
	n := 3
	for i := range n {
		n = 10
		fmt.Print(i, " ")
	}
	fmt.Println("n", n)
	// modifying loop var does not change iteration count
	cnt := 0
	for i := range 5 {
		i += 10
		cnt++
		_ = i
	}
	fmt.Println("cnt", cnt)
	// untyped constant
	const c = 2
	for i := range c {
		fmt.Printf("%T ", i)
	}
	fmt.Println()
	// range over int64 large-ish
	var big int64 = 3
	sum := int64(0)
	for i := range big {
		sum += i
	}
	fmt.Println("sum", sum)
	// break/continue
	for i := range 10 {
		if i == 2 {
			continue
		}
		if i == 5 {
			break
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
	// function call range expression evaluated once
	calls := 0
	get := func() int { calls++; return 3 }
	for range get() {
	}
	fmt.Println("calls", calls)
}
