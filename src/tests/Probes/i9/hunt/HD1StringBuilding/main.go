package main

import (
	"bytes"
	"fmt"
	"strings"
)

func main() {
	var sb strings.Builder
	sb.Grow(4)
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&sb, "%d,", i)
	}
	sb.WriteString("é")
	sb.WriteByte(0xff)
	fmt.Printf("%q %d\n", sb.String(), sb.Len())
	var buf bytes.Buffer
	buf.WriteString("abc")
	buf.WriteRune(0x10FFFF + 1)
	b := buf.Bytes()
	b[0] = 'X'
	fmt.Printf("%q %q\n", buf.String(), string(b))
	parts := []string{"a", "", "\xff", "é"}
	j := strings.Join(parts, "|")
	fmt.Printf("%q %d\n", j, len(j))
	fmt.Println(strings.Split("a,b,,c", ","), len(strings.Split("", ",")), strings.Fields("  a \t b\n"))
	fmt.Println(strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("é", "É"), strings.Compare("a", "b"))
	r := strings.NewReplacer("a", "1", "é", "E")
	fmt.Println(r.Replace("aébé"), strings.TrimSpace(" x\t"), strings.TrimRight("xxaxx", "x"))
	fmt.Println(strings.Count("cheese", "e"), strings.Count("five", ""), strings.LastIndex("go gopher", "go"))
	fmt.Println(bytes.Equal(nil, []byte{}), string(bytes.ToUpper([]byte("aé\xff"))))
}
