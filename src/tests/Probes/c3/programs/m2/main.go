package main

import (
	"fmt"
	"os"
	"strings"
)

type T struct{ s any }

func f(a any) string        { return fmt.Sprint(a) }
func v(a ...any) int        { return len(a) }
func p(s ...string) string  { return strings.Join(s, "") }
func bs(b []byte) int       { return len(b) }

const digits = "0123456789"

func main() {
	i := 2
	fmt.Fprintf(os.Stdout, "%s\n", digits[:i])
	fmt.Println(p("abc"[i:], "abc"))
	x := "abc"[i:]
	fmt.Println(x)
	fmt.Println(p("abc"[i:]) + digits[i:i+1])
	var sb strings.Builder
	sb.WriteString("     "[:i])
	sb.WriteByte("abc"[i])
	fmt.Println(sb.Len(), bs([]byte("abc"[:i])))
	switch "abc"[:i] {
	case "ab":
		fmt.Println("ab")
	}
	fmt.Println("abc"[:i] == "ab", "abc"[:i] < "b", len("abc"[:i]))
	var y string = "xyz"[1:]
	y += "xyz"[2:]
	fmt.Println(y)
}
