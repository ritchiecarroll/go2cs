package main

import "fmt"

func main() {
	n := 1
	s := "a"
	{
		n, s := func() (int, string) {
			n += 10
			s += "b"
			return n * 2, s + "c"
		}()
		fmt.Println(n, s)
	}
	fmt.Println(n, s)
	if n := func() int { n++; return n * 100 }(); n > 0 {
		fmt.Println(n)
	}
	fmt.Println(n)
}
