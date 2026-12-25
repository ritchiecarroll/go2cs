// gen1b writes a Go program about arithmetic between a typed variable and a constant, in every context
// a result can land in: any, a generic, an inferred variable, a field, a literal, an index, a shift count,
// a condition, a loop bound, a result, an argument.
// usage: gen1b [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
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

func limits(t intType) (min, max *big.Int) {
	one := big.NewInt(1)
	if t.signed {
		return new(big.Int).Neg(new(big.Int).Lsh(one, uint(t.bits-1))), new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits-1)), one)
	}
	return big.NewInt(0), new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits)), one)
}
func add(x *big.Int, d int64) string { return new(big.Int).Add(x, big.NewInt(d)).String() }

func main() {
	skip := map[int]bool{}
	for _, a := range os.Args[1:] {
		if f, err := os.Open(a); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
		}
	}
	var out strings.Builder
	id := 0
	unit := func(format string, args ...any) {
		id++
		if skip[id] {
			return
		}
		out.WriteString(strings.ReplaceAll(fmt.Sprintf(format, args...), "@", fmt.Sprint(id)) + "\n")
	}
	raw := func(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }
	raw(`package main

import "fmt"

type Kind uint8
type Small int8
type Dur int64
type Word uint
type Bits uint16
type F32 float32
type F64 float64

const five = 5
const third = 1.0 / 3

func show(id int, label string, xs ...any) {
	fmt.Printf("%%05d %%s", id, label)
	for _, x := range xs {
		fmt.Printf(" %%T:%%v", x, x)
	}
	fmt.Println()
}
func viaGen[T any](x T) any { return x }
func eq[T comparable](a, b T) bool { return a == b }
`)
	var calls []string
	for _, t := range ints {
		T := t.name
		min, max := limits(t)
		vals := []string{min.String(), add(min, 1), "1", "2", "7", "100", add(max, -1), max.String()}
		if t.signed {
			vals = append(vals, "-1", "-7", "0")
		}
		big1 := "100"
		calls = append(calls, "k_"+T)
		raw("const c_%s %s = 3\n\ntype h_%s struct {\n\tf %s\n\tg string\n}\n\nfunc inc_%s(a %s) %s { return a + 1 }\nfunc dbl_%s(a %s) (r %s) {\n\tr = a * 2\n\treturn\n}\n", T, T, T, T, T, T, T, T, T, T)
		raw("func k_%s() {\n\ttbl := [16]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}\n\tfor _, a := range []%s{%s} {", T, T, strings.Join(vals, ", "))
		unit("\t\tshow(@, \"%s const\", a, a+1, a-1, a*2, a/2, a%%3, a&0x0f, a|1, a^0x55, a&^1, a<<1, a>>1, 1+a, 2*a, %s-a, a+%s, a*3/3, a*%s)", T, big1, big1, big1)
		unit("\t\tshow(@, \"%s const chain\", a, -a+1, ^a+1, (a+1)*2, (a+%s)/2, a+1-1, a*a+1, a+c_%s, a*c_%s, a+five, five-a, a/c_%s, a%%five, a<<1>>1, a>>1<<1, (a+1)>>1, a<<7>>7, 1+a+1, 2*a/2, a-1+1)", T, big1, T, T, T)
		unit("\t\tshow(@, \"%s const any\", a, viaGen(a+1), viaGen(a*2), viaGen(a-1), viaGen(a<<1), viaGen(1+a), viaGen(a+five), viaGen(a+c_%s), eq(a+1, 1+a), eq(a*2, a+a), eq(a-1, a+1-2))", T, T)
		unit("\t\tshow(@, \"%s const cmp\", a, a+1 > a, a-1 < a, a+%s < 50, a*2 == 0, a*2 < a, a-1 == %s, a+1 == %s, a<<1 < a, a/2 <= a, a+1 != 1+a, 2*a >= a, a+five > five, a&1 == 0, a|1 == a, a^a == 0)", T, big1, max.String(), min.String())
		unit("\t\t{\n\t\t\tx := a + 1\n\t\t\tvar y = a * 2\n\t\t\tz := 1 + a\n\t\t\tx++\n\t\t\ty += 3\n\t\t\tz -= 2\n\t\t\tw := x + y*2 - z\n\t\t\tw <<= 1\n\t\t\tshow(@, \"%s inferred\", a, x, y, z, w)\n\t\t}", T)
		unit("\t\t{\n\t\t\th := h_%s{a + 1, \"h\"}\n\t\t\th.f *= 2\n\t\t\tsl := []%s{a + 1, a * 2, 1 - a}\n\t\t\tsl = append(sl, a+%s, a<<1)\n\t\t\tm := map[%s]int{a + 1: 1}\n\t\t\tm[a*2]++\n\t\t\tm[1+a]++\n\t\t\tar := [2]%s{a - 1, a + 1}\n\t\t\tshow(@, \"%s in literals\", a, h, sl, len(m), m[a+1], ar, struct{ f %s }{a * 3})\n\t\t}", T, T, big1, T, T, T, T)
		unit("\t\tshow(@, \"%s as index and count\", a, tbl[(a*3+1)&15], tbl[(a+1)&7], tbl[(a>>1)&15], 1<<((a+1)&7), uint32(1)<<(a&31), int64(-8)>>((a+1)&3), tbl[(a&3)+1:(a&3)+3], tbl[(a+five)&15])", T)
		unit("\t\t{\n\t\t\tn := 0\n\t\t\tfor i := a; i != a+3; i++ {\n\t\t\t\tn++\n\t\t\t}\n\t\t\tfor i := a + 2; i != a; i-- {\n\t\t\t\tn += 10\n\t\t\t}\n\t\t\tr := \"\"\n\t\t\tswitch a + 1 {\n\t\t\tcase %s:\n\t\t\t\tr = \"min\"\n\t\t\tcase 2, 3:\n\t\t\t\tr = \"small\"\n\t\t\tcase a - 1 + 2:\n\t\t\t\tr = \"self\"\n\t\t\t}\n\t\t\tif a+1 > a && a*2/2 == a {\n\t\t\t\tr += \" plain\"\n\t\t\t}\n\t\t\tshow(@, \"%s in statements\", a, n, r)\n\t\t}", min.String(), T)
		unit("\t\tshow(@, \"%s calls\", a, inc_%s(a), inc_%s(a+1), dbl_%s(a), dbl_%s(a)+1, inc_%s(a)*2, min(a, 3), max(a+1, a), min(a+1, a, 7), fmt.Sprint(a+1, a*2), float64(a+1), int64(a)+1, int64(a+1), %s(int64(a)+1) == a+1)", T, T, T, T, T, T, T)
		unit("\t\t{\n\t\t\tch := make(chan %s, 2)\n\t\t\tch <- a + 1\n\t\t\tch <- a * 2\n\t\t\tp := new(%s)\n\t\t\t*p = a + 1\n\t\t\t*p += 1\n\t\t\tvar i any = a + 1\n\t\t\tj, _ := i.(%s)\n\t\t\tf := func() %s { return a + 1 }\n\t\t\tshow(@, \"%s moved\", a, <-ch, <-ch, *p, i, j+1, f(), f()+1, i == any(a+1), i == any(1+a))\n\t\t}", T, T, T, T, T)
		raw("\t}\n}\n")
	}
	for _, T := range []string{"float32", "float64", "F32", "F64"} {
		calls = append(calls, "kf_"+T)
		raw("func kf_%s() {\n\tfor _, a := range []%s{0, 1, 0.1, 1.1, 3, 16777216, 1e-7, 123456.789, -0.3, 2.5e10} {", T, T)
		unit("\t\tshow(@, \"%s const\", a, a+0.1, a*3.141592653589793, a/3, a-0.3, a*0.1, 0.1+a, 1/a, a*third, a+1e-9, a*1e10*1e-10, a/0.1, a*2.5, a+1, 2*a, a-1)", T)
		unit("\t\tshow(@, \"%s const cmp\", a, a+0.1 == 0.1+a, a*3 == a+a+a, a/3*3 == a, a+0.2 > a, a*0.1 == a/10, a+0.1-0.1 == a, a*third == a/3, a+1 > a, a+1e-9 == a)", T)
		unit("\t\t{\n\t\t\tx := a + 0.1\n\t\t\tvar y = a * 3.3\n\t\t\tx *= 1.1\n\t\t\ty /= 7\n\t\t\tz := x*y + a*0.5\n\t\t\tz -= 0.25\n\t\t\tshow(@, \"%s inferred\", a, x, y, z, viaGen(a+0.1), viaGen(a*third), []%s{a + 0.1, a / 3}, float64(a+0.1), float32(a*3.3), int64(a*2.5), float64(a)*3.3)\n\t\t}", T, T)
		raw("\t}\n}\n")
	}
	raw("func main() {")
	for _, c := range calls {
		raw("\t%s()", c)
	}
	raw("}")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", id)
}
