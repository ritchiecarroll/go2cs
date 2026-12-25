package main

import "fmt"

type Flag bool

func raw(f Flag, s, t string) Flag          { return f && (s == `\`) != (t == ")") }
func raw2(f Flag, s string, c byte) Flag    { return f && (len(s+`\`)) > (int(c-'"')) }
func raw3(f Flag, s string, r rune) Flag    { return f && (s+`a"b`) != (string(r)+"(") }
func chr(f Flag, c, d byte) Flag            { return f && (c) == (d-'\'') }

func main() {
	fmt.Println(raw(true, `\`, ")"), raw(true, `\`, "x"), raw2(true, "ab", '#'), raw2(true, "", '0'))
	fmt.Println(raw3(true, "", 'a'), raw3(true, "a", '"'), chr(true, 1, 40), chr(true, 2, 40))
}
