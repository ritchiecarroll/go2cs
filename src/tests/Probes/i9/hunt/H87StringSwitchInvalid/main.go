package main

import "fmt"

func kind(s string) string {
	switch s {
	case "":
		return "empty"
	case "\xff":
		return "ff"
	case "é", "é":
		return "e-acute"
	case "a" + "b":
		return "ab"
	}
	return "other"
}

func main() {
	for _, s := range []string{"", "\xff", "é", "é", "ab", "\xc3\xa9", "x"} {
		fmt.Println(kind(s))
	}
	b := []byte{0xff}
	fmt.Println(kind(string(b)))
}
