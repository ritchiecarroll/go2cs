package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Str string
type BS []byte
type By byte
type Bys []By

func main() {
	bad := "a\xffb\xc0\xafc\xed\xa0\x80\xf4\x90\x80\x80z"
	for i, r := range bad {
		fmt.Printf("%d:%x ", i, r)
	}
	fmt.Println("01", len(bad), utf8.ValidString(bad))
	rs := []rune(bad)
	fmt.Println("02", len(rs), string(rs) == bad, len(string(rs)))
	fmt.Printf("03 %q %+q %x %v\n", bad, bad, bad, []byte(bad)[:3])
	b := []byte("hello")
	s := string(b)
	b[0] = 'J'
	fmt.Println("04", s, string(b))
	m := map[string]int{s: 1}
	b[0] = 'h'
	fmt.Println("05", m[string(b)], m["hello"])
	m[string(b[:2])] = 2
	b[0] = 'x'
	fmt.Println("06", m)
	b2 := []byte(s)
	b2[1] = 'E'
	fmt.Println("07", s, string(b2))
	sub := s[1:3]
	b3 := []byte(sub)
	b3 = append(b3, 'X')
	fmt.Println("08", s, sub, string(b3))
	b4 := append([]byte("ab"), s...)
	b4 = append(b4, sub[1])
	fmt.Println("09", string(b4), len(b4))
	n := copy(b4[1:], "ZZ")
	fmt.Println("10", n, string(b4))
	fmt.Println("11", string(rune(65)), string(rune(-1)) == "\ufffd", string(rune(0xd800)), string(rune(0x10ffff+1)) == "\uFFFD")
	st := Str("héllo")
	fmt.Println("12", len(st), len([]rune(st)), st[1], st[1:3], string(st[2]), Str([]rune{104, 233}) == st[:3])
	bs := BS(st)
	bs[0] = 'H'
	fmt.Println("13", string(bs), st, Str(bs))
	by := Bys(st)
	by[0]++
	fmt.Println("14", string(by), len(by))
	fmt.Println("15", "a\x00b" < "a\x00c", "a" < "a\x00", "\xff" > "z", strings.Compare("é", "z"), "Z" < "a", "" < "a")
	z := "a\x00b"
	fmt.Println("16", len(z), strings.Index(z, "\x00"), []byte(z))
	c := z + string([]byte{0xe2, 0x82})
	c += "\xac"
	fmt.Println("17", c, len(c), utf8.RuneCountInString(c))
	switch string(b2) {
	case "hEllo":
		fmt.Println("18 ok")
	default:
		fmt.Println("18 no")
	}
	var bb bytes.Buffer
	bb.WriteString("abc")
	pk := bb.Bytes()
	bb.Bytes()[0] = 'X'
	fmt.Println("19", bb.String(), string(pk))
	f := bytes.Fields([]byte(" ab cd "))
	f[0] = append(f[0], '!')
	fmt.Println("20", string(bytes.Join(f, []byte("|"))))
	src := []byte("a,b,c")
	sp := bytes.Split(src, []byte(","))
	sp[1][0] = 'Q'
	sp[0] = append(sp[0], 'W')
	fmt.Println("21", string(src), cap(sp[0]))
	tr := bytes.TrimSpace([]byte("  xy  "))
	fmt.Println("22", string(tr), len(tr), cap(tr))
	r := []rune("héy")
	r[1] = 'e'
	r = append(r, 0x1F600)
	fmt.Println("23", string(r), len(string(r)))
	const k = "konst\xfe"
	fmt.Println("24", len(k), k[5], []byte(k)[5])
	for i, c := range []byte("é") {
		fmt.Print(i, c, " ")
	}
	fmt.Println("25")
	var sb strings.Builder
	sb.WriteByte(0xe9)
	sb.WriteRune(0xe9)
	sb.WriteRune(-5)
	fmt.Printf("26 %x %d\n", sb.String(), sb.Len())
	arr := [3]byte([]byte("xyz"))
	ap := (*[2]byte)(b)
	ap[0] = '*'
	fmt.Println("27", arr, string(b), string(arr[:]))
	fmt.Println("28", strings.ToUpper("a\xffb") == "A\xffB", len(strings.ToUpper("a\xffb")), strings.Map(func(r rune) rune { return r }, "\xff") == "\xff", len(strings.ToValidUTF8("a\xff\xfeb", "?")))
	fmt.Println("29", strings.Split("a\xffb", ""), len(strings.Split("a\xffb", "")), strings.ContainsRune("\xff", utf8.RuneError), strings.IndexRune("a\xffb", utf8.RuneError))
	fmt.Println("30", strings.EqualFold("K", "\u212a"), strings.Trim("\xffa\xff", "\xff") == "a", strings.Fields("a\u00a0b\u2003c\x85d"))
	x := struct{ s string }{string(b)}
	b[1] = '#'
	fmt.Println("31", x.s, any(string(b)) == any("*#llo"))
	fmt.Println("32", string(b[:0]) == "", string([]byte(nil)) == "", []byte("") == nil, len([]rune("")))
	hm := map[[2]string]int{{"a", "b"}: 1}
	fmt.Println("33", hm[[2]string{string([]byte{'a'}), "b"}])
	fmt.Printf("34 %s|%v|%q|%x|%d\n", bs, bs, bs, bs, bs[:2])
	fmt.Printf("35 %s|%v|%q\n", by[:2], by[:2], []string{"a\xff", "\u200b"})
	it := 0
	for i := range "日本\xe6x" {
		it = it*10 + i
	}
	fmt.Println("36", it, "日本"[1:4] == "\x97\xa5\xe6")
	g := func(b []byte) string { d := string(b); b[0] = 'M'; return d + string(b) }
	fmt.Println("37", g([]byte("ab")))
	ss := []string{"a", "b"}
	ps := &ss[0]
	ss[0] += "z"
	*ps += "y"
	fmt.Println("38", ss, *ps)
}
