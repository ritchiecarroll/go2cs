package main

import (
	"fmt"
	"strings"
)

type T struct{ a [2]int }

func main() {
	s := "héllo wörld"
	parts := strings.Split(s, " ")
	b := []byte(parts[0])
	b = append(b, parts[1]...)
	fmt.Println("01", string(b), len(b))
	x := []byte("abc")
	y := append(x[:1], "ZZ"...)
	fmt.Println("02", string(x), string(y))
	x = append(x, x...)
	copy(x[2:], x)
	fmt.Println("03", string(x))
	rs := []rune(s)
	rs[1] = 'e'
	fmt.Println("04", s, string(rs), string(rs[6:8]))
	st := string(rs[:2])
	rs[0] = 'J'
	fmt.Println("05", st)
	key := []byte("k")
	m := map[string]int{}
	m[string(key)]++
	key[0] = 'j'
	m[string(key)]++
	fmt.Println("06", m)
	type P struct {
		name string
		b    []byte
	}
	p := P{"n", []byte("n")}
	q := p
	q.b[0] = 'X'
	q.name += "!"
	fmt.Println("07", p.name, string(p.b), q.name)
	var arr [5]byte
	n := copy(arr[:], "héllo")
	fmt.Println("08", n, arr, string(arr[:]) == "héll", string(arr[:3]))
	u := string(arr[:])
	arr[0] = 'z'
	fmt.Println("09", u)
	z := strings.Repeat("ab", 3)
	i := strings.IndexByte(z, 'b')
	fmt.Println("10", z[i:], z[len(z):] == "", z[:0] == "")
	c := s[1]
	c++
	fmt.Println("11", c, s[1], s[1] == 0xc3, string(s[1:3]), string(rune(s[1])))
	var acc string
	for i := 0; i < len(s); i++ {
		if s[i] < 0x80 {
			acc += string(s[i])
		}
	}
	fmt.Println("12", acc)
	h := [2]string{"a", "b"}
	h2 := h
	h2[0] += "c"
	fmt.Println("13", h, h2, strings.Join(h2[:], "-"))
	bs := [][]byte{[]byte("a"), []byte("b")}
	cp := append([][]byte{}, bs...)
	cp[0][0] = 'Q'
	cp[1] = []byte("new")
	fmt.Printf("14 %s %s\n", bs, cp)
	fmt.Println("15", "abc" < "abd", "ab" < "abc", "é" > "z", "" == s[:0], strings.Compare("a", "b"))
	f := strings.FieldsFunc("a1b2c3", func(r rune) bool { return r >= '0' && r <= '9' })
	f = append(f[:1], f[2:]...)
	fmt.Println("16", f, f[:3])
	r := []rune{0x48, -1, 0xD800, 0x110000, 0x49}
	fmt.Printf("17 %q %d %x\n", string(r), len(string(r)), string(r))
	t := "\xe4\xb8"
	t2 := t + "\xad"
	fmt.Println("18", len([]rune(t)), len([]rune(t2)), t2, []rune(t)[0] == 0xfffd)
	for i, r := range t + "a" {
		fmt.Print(i, ":", r, " ")
	}
	fmt.Println("19")
	buf := make([]byte, 0, 16)
	buf = fmt.Appendf(buf, "%d-%s", 5, "x")
	str := string(buf)
	buf = append(buf[:0], "overwritten"...)
	fmt.Println("20", str, string(buf))
	fmt.Println("21", strings.Title("hello wOrld"), strings.ToTitle("ß"), strings.ToUpper("ß"), strings.ToLower("İ") == "i̇")
	fmt.Println("22", strings.Replace("aaaa", "a", "b", 2), strings.LastIndex("go gopher", "go"), strings.TrimLeft("xxabc", "x"), strings.TrimFunc("123abc456", func(r rune) bool { return r < 'a' }))
	mb := map[byte]int{'a': 1}
	mb["abc"[0]]++
	fmt.Println("23", mb, 'a'+1, string(rune('a'+1)), "a"+string(rune('b')))
	var e []byte
	fmt.Println("24", string(e) == "", e == nil, len(append(e, ""...)), append(e, ""...) == nil)
	fmt.Printf("25 %v %s %x % x %#x %q %U\n", "a\xff", "a\xff", "a\xff", "a\xff", "a\xff", 'é', 'é')
	fmt.Printf("26 %5s|%-5s|%.2s|%5.1q|%c|%v\n", "é", "é", "héé", "éé", 0xe9, 'x')
	ss := strings.SplitAfter("a,b,c", ",")
	fmt.Println("27", ss, len(ss), strings.SplitN("a,b,c", ",", 2), strings.EqualFold("ÉCOLE", "école"))
	sw := func(s string) int {
		switch s {
		case "a", "b":
			return 1
		case "é":
			return 2
		case "\xff":
			return 3
		}
		return 0
	}
	fmt.Println("28", sw("b"), sw("é"), sw(string([]byte{0xff})), sw("\ufffd"), sw("c"))
}
