package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

type Name string
type Buf struct {
	data []byte
	str  string
}

func (b *Buf) Str() string   { return string(b.data) }
func (n Name) First() byte   { return n[0] }
func (n Name) Rest() Name    { return n[1:] }
func set(b []byte) string    { b[0] = '#'; return "set" }
func rev(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
func conv[T ~string | ~[]byte](x T) string { return string(x) }
func ln[T ~string | ~[]byte](x T) (int, byte) { return len(x), x[len(x)-1] }
func bs[T ~[]byte](x T) string { s := string(x); x[0] = '~'; return s }
func toB[S ~string](s S) []byte { b := []byte(s); b[0] ^= 0x20; return b }

func main() {
	// mutation after conversion in many shapes
	b := []byte("hello")
	m := map[string]string{"k": string(b)}
	sl := []string{string(b), string(b[1:])}
	st := struct{ s string }{string(b)}
	var i any = string(b)
	f := func(s string) func() string { return func() string { return s } }(string(b))
	ch := make(chan string, 1)
	ch <- string(b)
	bb := Buf{data: b, str: string(b)}
	c := string(b) + ""
	d := fmt.Sprint(string(b))
	nm := Name(b)
	arr := [1]string{string(b)}
	var sb strings.Builder
	sb.WriteString(string(b))
	defer func(s string) { fmt.Println("def", s) }(string(b))
	defer fmt.Println("def2", string(b))
	b[0] = 'J'
	fmt.Println("01", m, sl, st, i, f(), <-ch, bb.str, bb.Str(), c, d, nm, arr, sb.String())
	fmt.Println("02", string(b), set(b), string(b))
	s := string(b)
	t := set(b)
	fmt.Println("03", s, t, conv(b), conv("x"), conv(nm))
	x := conv(b)
	b[1] = '@'
	fmt.Println("04", x, string(b), bs(b), string(b), string(toB(nm)), nm)
	// if/switch with string(b)
	if q := string(b); q[0] == '~' {
		b[0] = '^'
		fmt.Println("05", q, string(b))
	}
	// compare
	fmt.Println("06", string(b) == "^@llo", string(b[:2]) < string(b[2:]), "z"+string(b[4:])+"z")
	// iterating invalid
	for _, s := range []string{"\xc3\x28", "\xe2\x28\xa1", "\xf0\x9f\x98", "\xf4\x90\x80\x80", "\xc0\x80", "\xed\xbf\xbf", "a\xc3", "😀\x80"} {
		var o []string
		for i, r := range s {
			o = append(o, fmt.Sprintf("%d:%x", i, r))
		}
		r, n := utf8.DecodeLastRuneInString(s)
		fmt.Print(o, len([]rune(s)), " ", r, n, " ", strconv.Quote(s), ";")
	}
	fmt.Println("07")
	fmt.Println("08", rev("añ😀b"), []byte(rev("a\xffb")), utf16.Encode([]rune("a😀")), string(utf16.Decode([]uint16{0xd83d, 0x61})))
	// strings funcs w/ invalid
	bad := "x\xffy\xfez"
	fmt.Println("09", strings.Split(bad, ""), len(strings.Split(bad, "")), strings.IndexByte(bad, 0xfe), strings.IndexRune(bad, utf8.RuneError), strings.Count(bad, ""), strings.LastIndex(bad, "\xfe"))
	fmt.Printf("10 %q %q %q %q\n", strings.Split(bad, "\xff"), strings.Replace(bad, "\xff", "\xfe", -1), strings.Trim("\xffa\xff", "\xff"), strings.Title(bad))
	fmt.Printf("11 %q %q %q\n", strings.EqualFold("\xff", "\xfe"), strings.TrimLeft("\u00e9abc", "é"), strings.TrimFunc(bad, func(r rune) bool { return r == 'x' }))
	fmt.Printf("12 %x % x %#x %X %s\n", bad, bad, bad, []byte(bad), []string{"a", "b\xff"})
	os.Stdout.WriteString("13 \xff\xfe raw\n")
	os.Stdout.Write([]byte("14 \x80\n"))
	fmt.Print("15 ", bad, "\n")
	println2(bad)
	mp := map[string]int{"b": 1, "a\xff": 2, "a": 3, "a\xfe": 4, "é": 5, "z": 6, "\xff": 7, "\uffff": 8, "😀": 9}
	keys := make([]string, 0)
	for k := range mp {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("16 %q\n", keys)
	fmt.Println("17", mp)
	// scanner reuse
	sc := bufio.NewScanner(strings.NewReader("one\ntwo\nthree\n"))
	var lines []string
	var raws [][]byte
	for sc.Scan() {
		lines = append(lines, sc.Text())
		raws = append(raws, append([]byte(nil), sc.Bytes()...))
	}
	fmt.Println("18", lines, string(raws[0]), string(raws[2]))
	bf := make([]byte, 4)
	rd := strings.NewReader("abcdefghij")
	var parts []string
	for {
		n, err := rd.Read(bf)
		if err == io.EOF {
			break
		}
		parts = append(parts, string(bf[:n]))
	}
	fmt.Println("19", parts)
	var bu bytes.Buffer
	bu.WriteString("abc")
	s1 := bu.String()
	bu.Reset()
	bu.WriteString("xyz")
	fmt.Println("20", s1, bu.String())
	n1, n2 := Name("héy"), Name("h")
	fmt.Println("21", n1.First(), n1.Rest(), len(n1.Rest()), n1[:1] == n2, n1 > n2, n1+n2)
	ap := []byte("ab")
	ap = append(ap[:1], "XYZ"[1:]...)
	ap2 := strconv.AppendInt(ap[:1], 42, 10)
	fmt.Println("22", string(ap), string(ap2), string(append([]byte(nil), n1...)))
	a, z := ln("abc")
	fmt.Println("23", a, z)
	bys := bytes.Split([]byte("a,b,c"), []byte(","))
	bys[0] = append(bys[0], '!')
	fmt.Printf("24 %s\n", bys)
	src := []byte("key=val")
	kk, vv, _ := bytes.Cut(src, []byte("="))
	src[0] = 'K'
	kk = append(kk, "..."...)
	fmt.Printf("25 %s %s %s\n", src, kk, vv)
	u := bytes.ToUpper(src)
	tr := bytes.TrimSpace([]byte("  hi  "))
	fmt.Println("26", string(u), string(src), string(tr), cap(tr) > 2)
	str := "abc"
	bt := []byte(str)
	bt[0] = 'Z'
	const cst = "abc"
	fmt.Println("27", str, cst, "abc", string(bt), str[0:0] == "", str[3:] == "")
	rn := []rune("abc")
	rs := string(rn)
	rn[0] = 'Q'
	fmt.Println("28", rs, string(rn), string(rn[0]), string(rune(0x1F600)), strconv.Itoa(int(rn[1])))
	by := byte(200)
	fmt.Println("29", string(rune(by)), len(string(rune(by))), by+100, string([]byte{by}) == "\xc8")
	fmt.Println("30", strings.Compare(string([]byte{0}), ""), len("\u0000"), "\x00a" < "a", `\x00`)
	lit := "日本語"
	fmt.Println("31", lit[0], lit[1:3], len(lit[1:3]), []rune(lit)[1], strings.Index(lit, "語"), lit[3:6])
	func() {
		defer func() { fmt.Println("32", recover()) }()
		j := 10
		fmt.Println(lit[j:])
	}()
	func() {
		defer func() { fmt.Println("33", recover()) }()
		j := 9
		fmt.Println(lit[j])
	}()
	w := []byte(lit)
	w = append(w[:3], w[6:]...)
	fmt.Println("34", string(w), string(w[:cap(w)][:9]))
	var ns []byte
	fmt.Println("35", string(ns) == "", ns == nil, append(ns, ""...) == nil, append([]byte{}, ""...) == nil, len(string(ns)))
	e, err := strconv.Unquote(`"\xff\u00e9"`)
	fmt.Println("36", []byte(e), err)
	fmt.Printf("37 %c %U %q %v %s\n", 'é', '😀', 'é', 'é', string('é'))
	fmt.Printf("38 %q %s %v %d\n", []byte("a\xff"), []byte("a"), [3]byte{1, 2, 3}, [3]byte{1, 2, 3})
	fmt.Printf("39 %s %x %q %v\n", [3]byte{'a', 'b', 'c'}, [3]byte{1, 2, 3}, [2]string{"a", "b"}, []string{})
}
func println2(s string) { for i := 0; i < len(s); i++ { fmt.Print(s[i], " ") }; fmt.Println() }
