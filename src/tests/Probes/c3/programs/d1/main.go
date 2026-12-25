package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

type MyS string
type MyB []byte
type Bt byte
type R rune

func key(b []byte, m map[string]int) int { return m[string(b)] }

func main() {
	b := []byte("hello")
	s := string(b)
	b[0] = 'J'
	fmt.Println("01", s, string(b))
	t := s[1:3]
	c := []byte(t)
	c[0] = 'X'
	fmt.Println("02", s, t, string(c), len(c), cap(c) >= 2)
	m := map[string]int{}
	k := []byte("ab")
	m[string(k)] = 1
	k[0] = 'z'
	fmt.Println("03", m, m["ab"], m[string(k)], key([]byte("ab"), m))
	bad := "a\xffb\xc0\xafc\xe2\x82"
	for i, r := range bad {
		fmt.Print(i, ":", r, " ")
	}
	fmt.Println("04", len(bad))
	fmt.Println("05", []rune(bad), []byte(bad), string([]rune(bad)) == bad)
	fmt.Printf("06 %q %x %+q %v\n", bad, bad, bad, utf8.ValidString(bad))
	fmt.Println("07", utf8.RuneCountInString(bad), len([]rune(bad)))
	fmt.Println("08", string([]rune{0xD800, 0x10FFFF, 0x110000, -1, 'a', 0}))
	fmt.Println("09", []byte(string(rune(0xD800))), []byte(string(rune(-5))), string(rune(65)))
	sur := "\xed\xa0\x80"
	for i, r := range sur {
		fmt.Print(i, ":", r, " ")
	}
	fmt.Println("10", []rune(sur))
	fmt.Println("11", bad[1], bad[1:2] == "\xff", bad[1:2] == "\uFFFD", bad == "a\xffb\xc0\xafc\xe2\x82")
	fmt.Println("12", "a" < "b", "a\xff" > "a\u00ff", "" < "\x00", strings.Compare("\xff", "\ufffd"))
	x := "héllo, 世界"
	fmt.Println("13", len(x), x[1], x[2], x[7:10], []byte(x[1:3]), x[len(x)-3:])
	mm := map[string]int{"\xff": 1, "\xfe": 2, "\ufffd": 3}
	fmt.Println("14", len(mm), mm["\xff"], mm["\xfe"], mm["\ufffd"])
	bs := append([]byte("ab"), "cd\xff"...)
	n := copy(bs[1:], "ZZ")
	fmt.Println("15", bs, n)
	ms := MyS("xyz")
	mb := MyB(ms)
	mb[0] = 'Q'
	fmt.Println("16", ms, string(mb), MyS(mb), MyS(mb[1:]))
	fmt.Printf("17 %T %T %s %v %x\n", ms, mb, mb, mb, ms)
	var sb strings.Builder
	sb.WriteString("a")
	s1 := sb.String()
	sb.WriteByte('b')
	sb.WriteRune('é')
	fmt.Println("18", s1, sb.String(), sb.Len())
	buf := bytes.NewBufferString("hello world")
	bb := buf.Bytes()
	ss := buf.String()
	bb[0] = 'H'
	fmt.Println("19", ss, buf.String())
	for i, r := range []byte("é") {
		fmt.Print(i, r, " ")
	}
	fmt.Println("20")
	conc := s
	conc += "!"
	conc += string('x')
	fmt.Println("21", s, conc, s+t+ms2(ms))
	switch string(b) {
	case "Jello":
		fmt.Println("22 match")
	default:
		fmt.Println("22 no")
	}
	bz := []byte("a\x00b")
	fmt.Println("23", len(string(bz)), string(bz) == "a\x00b", bytes.Equal(bz, []byte("a\x00b")))
	sx := strings.Split("a,b,c", ",")
	sx[0] += "1"
	fmt.Println("24", sx, strings.Join(sx, "-"))
	rs := []rune("añb")
	rs[1] = 'n'
	fmt.Println("25", string(rs), len(rs), string(rs[1:]))
	bts := []Bt("abc")
	bts[0] = 'z'
	rr := []R("aé")
	fmt.Println("26", string(bts), rr, string(rr))
	const cs = "const\xff"
	fmt.Println("27", len(cs), cs[5], []byte(cs)[5])
	raw := `a\n"` + "\t"
	fmt.Println("28", len(raw), raw)
	fmt.Println("29", strings.ToUpper("ß\xffi"), []byte(strings.ToUpper("a\xffi")), strings.Index("a\xffb", "\xff"))
	fmt.Println("30", strings.Map(func(r rune) rune { return r }, "a\xffb") == "a\xffb", strings.Fields(" a\xff b "), strings.ToValidUTF8("a\xffb", "?"))
	var a5 [5]byte
	copy(a5[:], "hi")
	sa := string(a5[:])
	a5[0] = 'H'
	fmt.Println("31", len(sa), sa[0], sa == "hi\x00\x00\x00")
	st := struct {
		s string
		b []byte
	}{"s", []byte("s")}
	st2 := st
	st2.b[0] = 'T'
	st2.s = "T"
	fmt.Println("32", st.s, string(st.b))
	fmt.Println("33", []byte("") == nil, []byte(nil) == nil, string([]byte(nil)) == "", len([]rune("")), []rune("") == nil)
	var ib any = "x\xff"
	fmt.Println("34", ib == any("x\xff"), ib == any("x\ufffd"), ib == any(MyS("x\xff")))
	fmt.Printf("35 %v %d %s|%5s|%-5s|%.2s|%5.1q\n", []byte("hi"), []byte("hi"), []byte("hi"), "é", "é", "éèê", "日本")
	h := "x"
	ph := &h
	h2 := *ph
	*ph += "y"
	fmt.Println("36", h, h2, h > h2)
	for i := range "aéb" {
		fmt.Print(i, " ")
	}
	fmt.Println("37")
	g := func(p []byte) string { defer func() { p[0] = '!' }(); return string(p) }
	pg := []byte("abc")
	fmt.Println("38", g(pg), string(pg))
	y := []byte("12345")
	yy := string(y[1:3]) + string(y[3:])
	y[1] = 'x'
	z := []string{string(y), string(y[:2])}
	y[0] = 'q'
	fmt.Println("39", yy, z)
	for i, ch := range string(y) {
		y[4] = 'E'
		if i == 4 {
			fmt.Println("40", string(ch))
		}
	}
	for i, ch := range []byte(string(y)) {
		y[4] = 'F'
		if i == 4 {
			fmt.Println("41", string(ch))
		}
	}
}
func ms2(m MyS) string { return string(m) }
