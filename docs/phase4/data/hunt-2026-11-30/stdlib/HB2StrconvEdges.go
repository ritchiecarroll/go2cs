package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, s := range []string{"123", "-0", "+5", "9223372036854775808", "-9223372036854775809", "1_000", "0x1f", "", " 1", "1e3"} {
		n, err := strconv.Atoi(s)
		fmt.Println(n, err)
	}
	for _, c := range []struct {
		s    string
		base int
		bits int
	}{{"ff", 16, 8}, {"-80", 16, 8}, {"0x1F", 0, 64}, {"0o17", 0, 64}, {"0b101", 0, 8}, {"1_0", 0, 64}, {"z", 36, 64}, {"300", 10, 8}} {
		n, err := strconv.ParseInt(c.s, c.base, c.bits)
		fmt.Println(n, err)
	}
	u, err := strconv.ParseUint("-1", 10, 64)
	fmt.Println(u, err)
	fmt.Println(strconv.FormatInt(-255, 36), strconv.FormatInt(-1<<63, 16), strconv.Itoa(-0))
	fmt.Println(strconv.Quote("\a\b\t\x00\x7f "), strconv.QuoteRune(0xFFFD), strconv.QuoteRuneToASCII('世'))
	s, err := strconv.Unquote(`"a\tbé"`)
	fmt.Println(s, err)
	_, err = strconv.Unquote(`'ab'`)
	fmt.Println(err)
	b, err := strconv.ParseBool("T")
	fmt.Println(b, err)
	_, err = strconv.ParseBool("yes")
	fmt.Println(err)
	fmt.Println(string(strconv.AppendInt([]byte("n="), -42, 10)), strconv.FormatFloat(-0.0, 'f', 2, 64))
}
