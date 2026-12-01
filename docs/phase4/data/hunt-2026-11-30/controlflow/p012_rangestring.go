package main

import "fmt"

func main() {
	s := "héllo, 世界"
	for i, r := range s {
		fmt.Print(i, ":", string(r), " ")
	}
	fmt.Println()
	for i := range s {
		fmt.Print(i, " ")
	}
	fmt.Println()
	bad := "a\xffb\xe4\xb8"
	for i, r := range bad {
		fmt.Printf("%d:%U ", i, r)
	}
	fmt.Println()
	for i := 0; i < len(s); i++ {
		fmt.Printf("%02x", s[i])
	}
	fmt.Println()
	b := []byte("xyz")
	for i, c := range b {
		b[i] = c - 32
	}
	fmt.Println(string(b))
	rs := []rune(s)
	fmt.Println(len(s), len(rs), string(rs[1]), string(rs[len(rs)-1]))
	// range over string reassigned in loop: original evaluated once
	t := "abc"
	for i, r := range t {
		t = "zzzzzz"
		fmt.Print(i, string(r), " ")
	}
	fmt.Println(t)
	// conversion of int to string via rune
	for _, n := range []int{65, 0x4e16, -1} {
		fmt.Printf("%q ", string(rune(n)))
	}
	fmt.Println()
}
