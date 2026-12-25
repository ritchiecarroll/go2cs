package main

import "fmt"

func main() {
	fmt.Printf("%d\n", "hi")
	fmt.Printf("%s\n", 42)
	fmt.Printf("%d %d\n", 1)
	fmt.Printf("%d\n", 1, 2)
	fmt.Printf("%z\n", 3)
	fmt.Printf("%!\n")
	fmt.Printf("100%\n")
	fmt.Printf("%[2]d %[1]d\n", 1, 2)
	fmt.Printf("%[3]d\n", 1)
	fmt.Printf("%.2s %x\n", nil, nil)
	var p *int
	fmt.Printf("%d %s\n", p, p)
	fmt.Println(fmt.Sprintf("%v", []any{nil}))
}
