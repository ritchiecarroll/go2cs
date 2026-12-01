package main

import "fmt"

func main() {
	var b byte = 'A'
	r := rune(b) + 1
	fmt.Println(r, string(r), b+1, string(rune(b+1)))
	s := "héllo"
	for i := 0; i < len(s); i++ {
		fmt.Print(s[i], " ")
	}
	fmt.Println()
	c := s[1]
	fmt.Printf("%T %v %c %q\n", c, c, c, c)
	x := 'a' - 'A'
	fmt.Printf("%T %v\n", x, x)
	var bs = []byte{'h', 0xC3, 0xA9}
	fmt.Println(string(bs), len(string(bs)), []rune(string(bs)))
	up := []byte("hello")
	for i := range up {
		up[i] -= 'a' - 'A'
	}
	fmt.Println(string(up))
	fmt.Println('a' < 'b', "a" < "b", byte('z')-byte('a'))
}
