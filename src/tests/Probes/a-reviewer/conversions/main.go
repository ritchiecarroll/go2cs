// gen2 writes a Go program about conversions: between every integer and float type, int to string,
// string to []rune and []byte and back with invalid UTF-8, defined types over each, conversions as map keys.
// usage: gen2 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"strings"
)

type intType struct {
	name   string
	bits   int
	signed bool
}

var ints = []intType{
	{"int8", 8, true}, {"int16", 16, true}, {"int32", 32, true}, {"int64", 64, true}, {"int", 64, true},
	{"uint8", 8, false}, {"uint16", 16, false}, {"uint32", 32, false}, {"uint64", 64, false}, {"uint", 64, false}, {"uintptr", 64, false},
	{"Kind", 8, false}, {"Small", 8, true}, {"Dur", 64, true}, {"Word", 64, false}, {"Bits", 16, false},
}
var floats = []string{"float32", "float64", "F32", "F64"}

func values(t intType) string {
	one := big.NewInt(1)
	add := func(x *big.Int, d int64) string { return new(big.Int).Add(x, big.NewInt(d)).String() }
	if t.signed {
		max := new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits-1)), one)
		min := new(big.Int).Neg(new(big.Int).Lsh(one, uint(t.bits-1)))
		return strings.Join([]string{min.String(), add(min, 1), "-100", "-1", "0", "1", "65", "100", add(max, -1), max.String()}, ", ")
	}
	max := new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits)), one)
	half := new(big.Int).Rsh(max, 1)
	return strings.Join([]string{"0", "1", "65", "100", "200", half.String(), add(half, 1), add(max, -1), max.String()}, ", ")
}

func inRange(t intType) string {
	v := []string{"0", "0.5", "1.5", "2.5", "100.99", "127.9"}
	if t.signed {
		v = append(v, "-0.5", "-1.5", "-2.5", "-100.99", "-128")
	} else {
		v = append(v, "255.9")
	}
	switch {
	case t.bits == 16 && t.signed:
		v = append(v, "32767.5", "-32768")
	case t.bits == 16:
		v = append(v, "65535.5")
	case t.bits == 32 && t.signed:
		v = append(v, "2147483520", "-2147483648", "16777216")
	case t.bits == 32:
		v = append(v, "4294967040")
	case t.bits == 64 && t.signed:
		v = append(v, "9223371487098961920", "-9223372036854775808", "9007199254740992")
	case t.bits == 64:
		v = append(v, "18446742974197923840", "9223372036854775808")
	}
	return strings.Join(v, ", ")
}

const strs = `"", "abc", "h\u00e9llo", "\u4e16\u754c", "\xff", "a\xffb", "\xe4\xb8", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xc0\x80", "a\x00b", "\U0001F600", "\xe4\xb8\x96\xe7", "\xff\xfe\xfd"`

type unit struct{ label, body string }

var units []unit

func u(label, format string, args ...any) { units = append(units, unit{label, fmt.Sprintf(format, args...)}) }

func build() {
	for _, s := range ints {
		for _, d := range ints {
			u(s.name+" to "+d.name, "for _, a := range []%s{%s} {\nd := %s(a)\nvar e %s = %s(a + a)\nshow(@, L, a, d, e, %s(a)+%s(a), %s(a>>1), viaGen(%s(a)), %s(a) == d, %s(%s(a)) == a)\n}", s.name, values(s), d.name, d.name, d.name, d.name, d.name, d.name, d.name, d.name, s.name, d.name)
		}
		for _, f := range floats {
			u(s.name+" to "+f, "for _, a := range []%s{%s} {\nd := %s(a)\nshow(@, L, a, d, %s(a)/3, %s(a+a), viaGen(%s(a)), %s(d) == a)\n}", s.name, values(s), f, f, f, f, s.name)
		}
	}
	for _, f := range floats {
		for _, d := range ints {
			u(f+" to "+d.name+" in range", "for _, a := range []%s{%s} {\nd := %s(a)\nvar e %s = %s(a / 2)\nshow(@, L, a, d, e, viaGen(%s(a)), %s(a)+1, %s(d) == a)\n}", f, inRange(d), d.name, d.name, d.name, d.name, d.name, f)
		}
		for _, g := range floats {
			u(f+" to "+g, "for _, a := range []%s{0, 0.1, -0.1, 1.5, 16777217, 1e-40, 3.4e38, %s(math.Inf(1)), %s(math.NaN()), 1.0000001, 0.3333333333333333} {\nd := %s(a)\nshow(@, L, a, d, %s(a*3), %s(a)*3, %s(d) == a, viaGen(d))\n}", f, f, f, g, g, g, f)
		}
	}
	u("float64 to float32 and back", "for _, a := range []float64{0.1, 1e40, -1e40, 1e-50, 16777217, 3.4028235e38, 3.4028236e38, 1.401298464324817e-45, 7e-46} {\nd := float32(a)\nshow(@, L, a, d, float64(d), float64(float32(a)) == a, float32(a)*2, float64(float32(a)*float32(a)))\n}")
	u("complex", "c := complex(1.5, -2.5)\nc64 := complex64(c)\nshow(@, L, c, c64, complex128(c64), real(c64), imag(c), complex128(c64) == c, complex(float32(1), 2))")
	// integer to string
	for _, t := range []string{"rune", "byte", "int32", "uint8", "R", "Kind", "int", "int64", "uint16"} {
		vals := "0, 65, 97, 127, 128, 200, 255"
		if t != "byte" && t != "uint8" && t != "Kind" {
			vals += ", 0x4e16, 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFFFD, 0xFFFF"
			if t != "uint16" {
				vals += ", 0x10000, 0x1F600, 0x10FFFF, 0x110000, 0x7FFFFFFF"
				vals += ", -1"
			}
		}
		u(t+" to string", "for _, a := range []%s{%s} {\ns := string(a)\nshow(@, L, int64(a), fmt.Sprintf(\"%%q %%x\", s, s), len(s), MyS(a), len(string(a)+\"!\"), []byte(string(a)))\n}", t, vals)
	}
	// strings, bytes and runes
	sb := func(label, body string) { u(label, "for _, s := range []string{%s} {\n%s\n}", strs, body) }
	sb("string to []byte and back", "b := []byte(s)\nt := string(b)\nshow(@, L, fmt.Sprintf(\"%q\", s), b, len(b), cap(b) >= len(b), t == s, fmt.Sprintf(\"%q\", t))")
	sb("string to []rune and back", "r := []rune(s)\nt := string(r)\nshow(@, L, fmt.Sprintf(\"%q\", s), r, len(r), t == s, fmt.Sprintf(\"%q %x\", t, t), utf8.RuneCountInString(s), utf8.ValidString(s))")
	sb("range over a string", "out := \"\"\nfor i, r := range s {\nout += fmt.Sprintf(\"%d:%x \", i, r)\n}\nn := 0\nfor range s {\nn++\n}\nshow(@, L, fmt.Sprintf(\"%q\", s), out, n)")
	sb("range over []rune(s) and []byte(s)", "out := \"\"\nfor i, r := range []rune(s) {\nout += fmt.Sprintf(\"%d:%x \", i, r)\n}\nfor i, b := range []byte(s) {\nout += fmt.Sprintf(\"%d=%x \", i, b)\n}\nshow(@, L, out)")
	sb("the bytes are a copy", "b := []byte(s + \"z\")\nt := string(b)\nb[0] = 'X'\nb2 := []byte(t)\nb2[len(b2)-1] = 'Y'\nshow(@, L, fmt.Sprintf(\"%q %q %q %q\", s, t, b, b2))")
	sb("the runes are a copy", "r := []rune(s + \"z\")\nt := string(r)\nr[0] = 'X'\nr2 := []rune(t)\nr2[len(r2)-1] = 'Y'\nshow(@, L, fmt.Sprintf(\"%q %q %q\", t, string(r), string(r2)))")
	sb("defined string, bytes and runes", "ms := MyS(s)\nmb := MyB(s)\nmr := MyR(s)\nshow(@, L, fmt.Sprintf(\"%q\", ms), mb, mr, string(mb) == s, string(mr) == string([]rune(s)), MyS(mb) == ms, []byte(ms), len(MyR(ms)), string(MyB(ms)) == string(ms), MyS(MyR(ms)) == MyS(string([]rune(s))))")
	sb("indexing and slicing", "if len(s) >= 2 {\nshow(@, L, s[0], s[len(s)-1], fmt.Sprintf(\"%q %q %q\", s[1:], s[:1], string(s[0])), string(rune(s[0])), []byte(s[1:]), []rune(s[:len(s)-1]), string([]byte(s)[1:]))\n}")
	sb("append and copy from a string", "b := append([]byte(\"ab\"), s...)\nc := make([]byte, 3)\nn := copy(c, s)\nb = append(b, \"!\"...)\nshow(@, L, b, c, n, string(append([]byte(nil), s...)) == s, string(append([]rune(s), 'x')), fmt.Sprintf(\"%q\", strings.ToValidUTF8(s, \"?\")))")
	sb("comparisons and concatenation", "t := string([]byte(s))\nshow(@, L, s == t, s < \"b\", s+t == t+s, len(s+string(rune(0x4e16))), strings.Compare(s, \"a\\xffb\"), string(s) >= s, []byte(s+\"\") != nil, utf8.FullRuneInString(s))")
	sb("decode by hand", "out := \"\"\nfor i := 0; i < len(s); {\nr, w := utf8.DecodeRuneInString(s[i:])\nout += fmt.Sprintf(\"%x/%d \", r, w)\ni += w\n}\nr, w := utf8.DecodeLastRuneInString(s)\nshow(@, L, out, r, w)")
	sb("as map key and switch", "m := map[string]int{}\nm[string([]byte(s))]++\nm[string([]rune(s))]++\nm[s]++\nmm := map[MyS]int{MyS(s): 1}\nmm[MyS([]byte(s))]++\nk := \"\"\nswitch string([]rune(s)) {\ncase s:\nk = \"same\"\ndefault:\nk = \"changed\"\n}\nshow(@, L, len(m), m[s], len(mm), mm[MyS(s)], k)")
	u("runes to string", "for _, r := range [][]rune{{}, {'a', 'b'}, {0x4e16, 0x754c}, {0xD800}, {-1}, {0x110000}, {'a', 0xDFFF, 'b'}, {0x10FFFF, 0}, {0xFFFD}, {0x1F600, 0x7FFFFFFF}} {\ns := string(r)\nshow(@, L, r, fmt.Sprintf(\"%%q %%x\", s, s), len(s), []rune(s), MyS(r), string(MyR(r)) == s)\n}")
	u("bytes to string", "for _, b := range [][]byte{nil, {}, {'a'}, {0xff}, {0xe4, 0xb8, 0x96}, {0xe4, 0xb8}, {0, 1, 2}, {0xf0, 0x9f, 0x98, 0x80}} {\ns := string(b)\nshow(@, L, b, fmt.Sprintf(\"%%q\", s), len(s), []rune(s), []byte(s), b == nil, []byte(s) == nil, MyS(b), string(MyB(b)) == s)\n}")
	u("string builder paths", "b := []byte(\"hello\")\ns1 := string(b[1:3])\ns2 := string(b[:0])\nb[1] = 'E'\nr := []rune(\"h\\u00e9llo\")\ns3 := string(r[1:3])\nr[1] = 'E'\nshow(@, L, s1, s2 == \"\", s3, string(b), string(r), string(b[1]), string(r[1]))")
	// conversions as map keys
	u("converted integers as map keys", "m := map[any]int{}\nvar x int = 1\nm[int8(x)]++\nm[int16(x)]++\nm[uint8(x)]++\nm[Kind(x)]++\nm[Small(x)]++\nm[int(x)]++\nm[int64(x)]++\nm[float64(x)]++\nm[float32(x)]++\nm[rune(x)]++\nm[int32(x)]++\nm[byte(x)]++\nm[string(rune(x+64))]++\nm[MyS(\"A\")]++\nm[uintptr(x)]++\nshow(@, L, len(m), m[int32(1)], m[uint8(1)], m[1], m[Kind(1)], m[1.0], m[\"A\"], m[MyS(\"A\")], m[int64(1)], m[uint(1)])")
	u("narrowed keys collide", "m := map[uint8]string{}\nfor _, x := range []int{1, 257, 513, 2, -254, 255, -1} {\nm[uint8(x)] += fmt.Sprint(x, \" \")\n}\nn := map[int8]int{}\nfor _, x := range []uint16{127, 128, 255, 256, 65535, 383} {\nn[int8(x)]++\n}\nk := map[Kind]int{}\nk[Kind(300%%256)]++\nvar y uint16 = 300\nk[Kind(y)]++\nshow(@, L, len(m), m[1], m[2], m[255], len(n), n[127], n[-128], n[-1], n[0], k)")
	u("float keys", "m := map[float32]int{}\nfor _, x := range []float64{0.1, 0.1000000001, 1e-50, 0, 16777217, 16777216} {\nm[float32(x)]++\n}\nz := 0.0\nn := map[float64]int{}\nn[z]++\nn[-z]++\nn[float64(float32(0.1))]++\nn[0.1]++\nnan := math.NaN()\nn[nan]++\nn[nan]++\ni := map[int]int{}\nfor _, f := range []float64{1.9, 1.1, -1.9, -1.1, 2} {\ni[int(f)]++\n}\nshow(@, L, len(m), m[0.1], m[0], m[16777216], len(n), n[0], n[0.1], i)")
	u("string keys from bytes and runes", "m := map[string]int{}\nb := []byte(\"key\")\nm[string(b)] = 1\nb[0] = 'K'\nm[string(b)] = 2\nr := []rune(\"key\")\nm[string(r)] += 10\nm[string(rune(107))+\"ey\"] += 100\nv, ok := m[string(b[:0])]\nshow(@, L, len(m), m[\"key\"], m[\"Key\"], v, ok, m[string([]byte{'k', 'e', 'y'})])")
	u("array keys from slices", "m := map[[2]byte]int{}\nb := []byte{1, 2, 3}\nm[[2]byte(b)]++\nb[0] = 9\nm[[2]byte(b)]++\nm[[2]byte(b[1:])]++\nk := [2]byte(b)\nb[1] = 7\nm[k]++\nshow(@, L, len(m), m[[2]byte{1, 2}], m[[2]byte{9, 2}], m[[2]byte{2, 3}], k, b)")
	u("struct keys with converted fields", "type key struct {\na int8\nb Kind\ns string\n}\nm := map[key]int{}\nfor _, x := range []int{1, 257, -255} {\nm[key{int8(x), Kind(x), string(rune(x&0x7f + 64))}]++\n}\nshow(@, L, len(m), m[key{1, 1, \"A\"}])")
	// defined types that share
	u("defined slice and map types share", "sl := []int{1, 2, 3}\nids := IDs(sl)\nids[0] = 99\nback := []int(ids)\nback[1] = 77\nm := map[string]int{\"a\": 1}\nreg := Reg(m)\nreg[\"b\"] = 2\nshow(@, L, sl, ids, back, len(m), len(map[string]int(reg)), ids.sum(), IDs(sl[1:]).sum())")
	u("struct types with the same fields", "p := P1{1, \"x\", [2]int{3, 4}}\nq := P2(p)\nq.arr[0] = 99\nq.a++\nr := P1(q)\nr.arr[1] = 77\nshow(@, L, p, q, r, P2(p) == P2(P1(P2(p))), struct {\na   int\nb   string\narr [2]int\n}(p))")
	u("pointer conversion shares", "p := P1{1, \"x\", [2]int{3, 4}}\nq := (*P2)(&p)\nq.a = 50\nq.arr[1] = 60\nk := Kind(7)\nu8 := (*uint8)(&k)\n*u8 = 9\nshow(@, L, p, *q, k, *u8)")
	u("slice to array copies", "s := []int{1, 2, 3, 4}\na := [4]int(s)\ns[0] = 99\nb := [2]int(s[2:])\ns[2] = 88\nz := [0]int(s)\nshow(@, L, s, a, b, len(z), [3]int(s[:3]) == [3]int{99, 2, 88}, A2([]int{5, 6}))")
	u("slice to array too short", "s := []int{1, 2}\na := [3]int(s)\nshow(@, L, a)")
	u("sign and width", "var a int8 = -1\nvar b uint8 = 200\nvar c int32 = -2147483648\nvar d uint64 = 1 << 63\nshow(@, L, uint8(a), uint16(a), uint32(a), uint64(a), int8(b), int16(b), int64(int8(b)), uint64(c), int64(uint32(c)), int8(c), int64(d), int32(d>>32), uint16(int8(b)), uint32(int16(int8(b))), Kind(a), Small(b), Dur(d), Word(a), Bits(c>>16), int(Small(b))*2)")
	u("conversion feeding arithmetic", "var a uint8 = 200\nvar b uint8 = 100\nvar i int16 = -300\nshow(@, L, int(a)+int(b), a+b, int(a+b), uint16(a)*uint16(b), uint16(a*b), int8(a)+int8(b), uint8(i), uint8(i)+a, int(a)-int(b)*3, uint(a)-uint(b)*3, float32(a)/float32(b), int(float64(a)*1.5), uint8(float64(b)*2.5), a/b*b, int(a)<<8|int(b), uint8(int(a)<<1), int32(i)<<20>>20, uint32(i)>>28, -int(a), -a, ^uint8(i), uint8(^i))")
	u("channel, func and interface conversions", "ch := make(chan int, 1)\nro := (<-chan int)(ch)\nso := (chan<- int)(ch)\nso <- 5\ntype op func(int) int\nf := op(func(x int) int { return x * 2 })\ng := (func(int) int)(f)\nvar st fmt.Stringer = Dur(5)\nvar a any = st\ns2, ok := a.(fmt.Stringer)\nd, ok2 := a.(Dur)\n_, ok3 := a.(int64)\nshow(@, L, <-ro, f(3), g(4), st, s2.String(), ok, d+1, ok2, ok3, any(Kind(3)) == any(uint8(3)), any(Kind(3)) == any(Kind(3)))")
}

func main() {
	skip := map[int]bool{}
	if len(os.Args) > 1 {
		if f, err := os.Open(os.Args[1]); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
		}
	}
	build()
	var out strings.Builder
	out.WriteString(`package main

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

type Kind uint8
type Small int8
type Dur int64
type Word uint
type Bits uint16
type F32 float32
type F64 float64
type R rune
type MyS string
type MyB []byte
type MyR []rune
type IDs []int
type Reg map[string]int
type A2 [2]int
type P1 struct {
	a   int
	b   string
	arr [2]int
}
type P2 struct {
	a   int
	b   string
	arr [2]int
}

func (d Dur) String() string { return fmt.Sprintf("dur(%d)", int64(d)) }
func (ids IDs) sum() (n int) {
	for _, v := range ids {
		n += v
	}
	return
}

var _ = math.Pi
var _ = strings.Compare
var _ = utf8.RuneError

func show(id int, label string, xs ...any) {
	fmt.Printf("%05d %s |", id, label)
	for _, x := range xs {
		fmt.Printf(" %T:%v", x, x)
	}
	fmt.Println()
}
func guard(id int, label string) {
	if r := recover(); r != nil {
		fmt.Printf("%05d %s | PANIC %v\n", id, label, r)
	}
}
func viaGen[T any](x T) any { return x }
`)
	var calls []string
	for i, un := range units {
		id := i + 1
		if skip[id] {
			continue
		}
		label := fmt.Sprintf("%q", un.label)
		body := strings.ReplaceAll(strings.ReplaceAll(un.body, "@", fmt.Sprint(id)), ", L,", ", "+label+",")
		fmt.Fprintf(&out, "\nfunc u%d() {\n\tdefer guard(%d, %s)\n%s\n}\n", id, id, label, body)
		calls = append(calls, fmt.Sprintf("u%d", id))
	}
	out.WriteString("\nfunc main() {\n")
	for _, c := range calls {
		out.WriteString("\t" + c + "()\n")
	}
	out.WriteString("}\n")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", len(units), "skipped:", len(skip))
}
