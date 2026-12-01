package main

import "fmt"

func main() {
	for _, s := range []string{"a\u2029b", "a\u2028c", "\u00e9a", "a\u0085b", "\U0001F600"} {
		fmt.Printf("%q %d\n", s, len(s))
	}
	raw := []string{`\u00e9`, `\U0001F600`}
	for _, s := range raw {
		fmt.Printf("%q %d\n", s, len(s))
	}
	fmt.Println('\u00e9', '\u2028')
}
