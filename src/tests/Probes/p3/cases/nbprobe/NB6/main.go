package main

import "fmt"

type Flag bool

func fp(f Flag, s, t string) Flag { return f && (s+`\`) != ("a\"b"+t) }

func main() {
	fmt.Println(fp(true, "", ""), fp(true, "a", `b\`), fp(false, "", ""))
}
