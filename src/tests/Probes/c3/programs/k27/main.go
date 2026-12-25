package main

import "fmt"

type big int64

func main() {
	i := int64(1<<32 + 65)
	n := 1<<32 + 66
	b := big(1<<32 + 67)
	r := rune(-1)
	s := 0xD800
	i16 := int16(-5)
	fmt.Printf("%q %q %q %q %q %q\n", string(i), string(n), string(b), string(r), string(s), string(i16))
}
