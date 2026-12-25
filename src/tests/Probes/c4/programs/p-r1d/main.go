package main

import "fmt"

func try(name string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(name, r) } }()
	f()
}

func main() {
	i, j, big := 1, 5, 1<<40
	fmt.Println("abcdef"[i:][2], "abcdef"[1:][j-1], ("abc")[i], ("ab" + "cd")[i], ("ab" + "cd")[2], "abc"[i:][0:][1])
	try("a", func() { fmt.Println("abc"[i:][2]) })
	try("b", func() { fmt.Println("abc"[i:][j]) })
	try("c", func() { fmt.Println("abc"[i:][big]) })
	try("d", func() { fmt.Println("abc"[j:]) })
	try("e", func() { fmt.Println("abc"[i:][j:]) })
	try("f", func() { var a any = "abc"[j:]; fmt.Println(a) })
	try("g", func() { fmt.Println("abc"[2:i]) })
	try("h", func() { fmt.Println("abc"[-i+1 : i+big]) })
	try("k", func() { for range "abc"[j:] { } })
	try("l", func() { defer fmt.Println("abc"[j:]) })
	try("m", func() { switch "abc"[j:] { case "": fmt.Println("no") } })
	try("n0", func() { var s string = "abc"[i:][9:]; fmt.Println(s) })
	try("n", func() { fmt.Println(("abc" + "def")[i:][9:]) })
	k := "abc"[i:][0]
	k++
	fmt.Printf("%c %T\n", k, k)
	var u8 uint8 = 1
	fmt.Println("abc"[u8:], "abc"[u8:][u8], "abc"[:u8], "abc"[:], "abc"[0:3], "abc"[3:], "abc"[:0] == "")
}
