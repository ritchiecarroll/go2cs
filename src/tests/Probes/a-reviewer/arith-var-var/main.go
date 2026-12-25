// gen1 writes a Go program that exercises integer and float arithmetic on typed variables.
// usage: gen1 [skipfile] > main.go ; skipfile holds one unit id per line to leave out.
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

var (
	out  strings.Builder
	skip = map[int]bool{}
	id   int
)

// unit writes one numbered statement group; every "@" in it becomes the unit's id.
func unit(format string, args ...any) {
	id++
	if skip[id] {
		return
	}
	out.WriteString(strings.ReplaceAll(fmt.Sprintf(format, args...), "@", fmt.Sprint(id)))
	out.WriteString("\n")
}
func raw(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }

func limits(t intType) (min, max *big.Int) {
	one := big.NewInt(1)
	if t.signed {
		max = new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits-1)), one)
		min = new(big.Int).Neg(new(big.Int).Lsh(one, uint(t.bits-1)))
	} else {
		max = new(big.Int).Sub(new(big.Int).Lsh(one, uint(t.bits)), one)
		min = big.NewInt(0)
	}
	return
}
func add(x *big.Int, d int64) string { return new(big.Int).Add(x, big.NewInt(d)).String() }

func values(t intType) []string {
	min, max := limits(t)
	if t.signed {
		return []string{min.String(), add(min, 1), "-7", "-1", "0", "1", "2", "7", add(max, -1), max.String()}
	}
	half := new(big.Int).Rsh(max, 1)
	return []string{"0", "1", "2", "7", half.String(), add(half, 1), add(max, -1), max.String()}
}
func pairs(t intType) [][2]string {
	min, max := limits(t)
	if t.signed {
		return [][2]string{{max.String(), "1"}, {min.String(), "1"}, {min.String(), "-1"}, {"-7", "2"}, {"7", "-2"}, {max.String(), max.String()}, {min.String(), min.String()}, {"0", "7"}}
	}
	half := new(big.Int).Rsh(max, 1)
	return [][2]string{{max.String(), "1"}, {"0", "1"}, {"7", "2"}, {half.String(), "2"}, {max.String(), max.String()}, {"1", max.String()}, {add(half, 1), half.String()}}
}

var lvalues = []struct{ kind, setup, target, read string }{
	{"var", "x := a", "x", "x"},
	{"field", "var s struct {\n\t\t\t\tf T\n\t\t\t\tg string\n\t\t\t}\n\t\t\ts.f = a", "s.f", "s.f"},
	{"slice", "sl := []T{0, a}", "sl[1]", "sl[1]"},
	{"array", "arr := [3]T{a, a, a}", "arr[2]", "arr[2]"},
	{"map", "m := map[string]T{\"k\": a}", "m[\"k\"]", "m[\"k\"]"},
	{"ptr", "x := a\n\t\t\tp := &x", "*p", "x"},
	{"ptrfield", "s := &struct{ f T }{a}", "s.f", "s.f"},
	{"slicestruct", "ss := []struct{ f T }{{a}}", "ss[0].f", "ss[0].f"},
	{"structarr", "var s struct{ arr [2]T }\n\t\t\ts.arr[1] = a", "s.arr[1]", "s.arr[1]"},
	{"grid", "var grid [2][2]T\n\t\t\tgrid[1][0] = a", "grid[1][0]", "grid[1][0]"},
	{"mapkey", "mm := map[T]T{a: a}", "mm[a]", "mm[a]"},
}

func main() {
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
	raw(`package main

import (
	"fmt"
	"math"
)

type Kind uint8
type Small int8
type Dur int64
type Word uint
type Bits uint16
type F32 float32
type F64 float64

func show(id int, label string, xs ...any) {
	fmt.Printf("%%05d %%s", id, label)
	for _, x := range xs {
		fmt.Printf(" %%T:%%v", x, x)
	}
	fmt.Println()
}
func try(id int, label string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%%05d %%s PANIC %%v\n", id, label, r)
		}
	}()
	show(id, label, f())
}
func viaGen[T any](x T) any { return x }
func eq[T comparable](a, b T) bool { return a == b }

var _ = math.Pi
`)
	var calls []string
	fn := func(name string) { calls = append(calls, name); raw("func %s() {", name) }
	for _, t := range ints {
		T := t.name
		vals := strings.Join(values(t), ", ")
		// binary operators over every pair of values
		fn("arith_" + T)
		raw("\tvals := []%s{%s}\n\tfor _, a := range vals {\n\t\tfor _, b := range vals {", T, vals)
		for _, op := range []string{"+", "-", "*", "&", "|", "^", "&^"} {
			unit("\t\t\tshow(@, \"%s a%sb\", a, b, a%sb)", T, op, op)
		}
		unit("\t\t\tif b != 0 {\n\t\t\t\tshow(@, \"%s a/b a%%b\", a, b, a/b, a%%b)\n\t\t\t}", T)
		unit("\t\t\tshow(@, \"%s gen\", a, b, viaGen(a+b), viaGen(a*b), viaGen(a-b), viaGen(a^b), viaGen(-a), viaGen(^a))", T)
		unit("\t\t\t{\n\t\t\t\tvar r %s = a - b\n\t\t\t\tvar q = a * b\n\t\t\t\tshow(@, \"%s var\", a, b, r, q, eq(r, a-b), eq(a*b, q))\n\t\t\t}", T, T)
		unit("\t\t\tshow(@, \"%s cmp\", a, b, a+b < a, a*b > b, a-b <= b, a+b == b+a, a-b != b-a, a&b >= a|b, a^b == 0, -a == a, a+1 > a, a-1 < a)", T)
		unit("\t\t\tshow(@, \"%s chain\", a, b, (a+b)>>1, (a+b)/2, a*b+a, a+b*b, -a, ^a, +a, (a^b)&^a, a-b-b, a*b*b, (a+b)*(a-b), a<<1>>1, a>>1<<1, (a|b)<<1, ^a>>1, -a>>1, a+b+1, a*2+b*2)", T)
		unit("\t\t\tif a+b > a-b && a*b != a {\n\t\t\t\tshow(@, \"%s if\", a, b)\n\t\t\t}", T)
		raw("\t\t}\n\t}\n}\n")
		// shifts by counts of several types, at and past the width
		fn("shift_" + T)
		raw("\tvals := []%s{%s}\n\tcounts := []uint{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 200}\n\tfor _, a := range vals {\n\t\tfor _, c := range counts {", T, vals)
		raw("\t\t\tc8, ci, c16, c64, ck := uint8(c), int(c), int16(c), uint64(c), Kind(c)")
		unit("\t\t\tshow(@, \"%s <<c >>c\", a, c, a<<c, a>>c)", T)
		unit("\t\t\tshow(@, \"%s uint8 count\", a, c, a<<c8, a>>c8)", T)
		unit("\t\t\tshow(@, \"%s int count\", a, c, a<<ci, a>>ci)", T)
		unit("\t\t\tshow(@, \"%s int16 count\", a, c, a<<c16, a>>c16)", T)
		unit("\t\t\tshow(@, \"%s uint64 count\", a, c, a<<c64, a>>c64)", T)
		unit("\t\t\tshow(@, \"%s Kind count\", a, c, a<<ck, a>>ck)", T)
		unit("\t\t\t{\n\t\t\t\tx, y, z := a, a, a\n\t\t\t\tx <<= c\n\t\t\t\ty >>= c\n\t\t\t\tz >>= ci\n\t\t\t\tshow(@, \"%s <<= >>=\", a, c, x, y, z)\n\t\t\t}", T)
		unit("\t\t\t{\n\t\t\t\tvar z %s = 1 << c\n\t\t\t\tvar w = 1 << c\n\t\t\t\tshow(@, \"%s 1<<c\", a, c, z, w, a+1<<c, a|1<<(c&3), 1<<c8, uint32(1)<<c, int64(-1)<<ci)\n\t\t\t}", T, T)
		unit("\t\t\tshow(@, \"%s shift mix\", a, c, a<<c>>c, a>>c<<c, (a<<1)>>c8, a<<(c%%3), a>>(c8&7), a<<(c8+c8), viaGen(a<<c), viaGen(a>>ci))", T)
		raw("\t\t}\n\t}")
		unit("\ttry(@, \"%s negative count\", func() any {\n\t\tn := -1\n\t\tvar a %s = 1\n\t\treturn a << n\n\t})", T, T)
		unit("\ttry(@, \"%s negative count >>\", func() any {\n\t\tvar n int8 = -3\n\t\tvar a %s = 1\n\t\treturn a >> n\n\t})", T, T)
		unit("\ttry(@, \"%s divide by zero\", func() any {\n\t\tvar a, z %s = 7, 0\n\t\treturn a / z\n\t})", T, T)
		unit("\ttry(@, \"%s remainder by zero\", func() any {\n\t\tvar a, z %s = 7, 0\n\t\treturn a %% z\n\t})", T, T)
		unit("\ttry(@, \"%s /= zero in a map\", func() any {\n\t\tvar z %s\n\t\tm := map[string]%s{\"k\": 7}\n\t\tm[\"k\"] /= z\n\t\treturn m[\"k\"]\n\t})", T, T, T)
		raw("}\n")
		// the result as an index, a slice bound, a shift count, a map key, a size
		fn("index_" + T)
		raw("\ttbl := [16]int{0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150}\n\tsl := tbl[:]\n\tstr := \"0123456789abcdef\"\n\tvar i, j %s = 3, 2", T)
		unit("\tshow(@, \"%s index\", tbl[i+j], tbl[i*j], tbl[i<<1], tbl[i&j], tbl[i|j], tbl[i-j], tbl[i/j], tbl[i%%j], tbl[i^j], sl[i+j], sl[i*j+j], str[i+j], str[i<<j])", T)
		unit("\tshow(@, \"%s bounds\", sl[i:i+j], sl[j:i*j:i*j+1], str[j:i+j], sl[:i<<1], sl[i|j:], len(sl[i-j:i+j]), cap(sl[i:i+j:i*j+j]))", T)
		unit("\tshow(@, \"%s as count\", 1<<(i+j), 1<<(i*j), uint64(1)<<(i+j), i<<(i-j), int32(7)>>(i&j), uint8(1)<<(i+j+j), int8(-128)>>(i*j), i<<i<<j)", T)
		unit("\t{\n\t\tm := map[%s]string{i + j: \"five\", i * j: \"six\"}\n\t\tm[i<<j]= \"twelve\"\n\t\tm[i-j] += \"one\"\n\t\tshow(@, \"%s map key\", m[5], m[i+j+1], m[12], m[i/j], len(m))\n\t}", T, T)
		unit("\t{\n\t\tmk := make([]int, i, i+j)\n\t\tmm := make(map[int]int, i*j)\n\t\tch := make(chan int, i-j)\n\t\tshow(@, \"%s sizes\", len(mk), cap(mk), len(mm), cap(ch))\n\t}", T)
		unit("\t{\n\t\tn := 0\n\t\tfor k := i - j; k < i+j; k++ {\n\t\t\tn += int(k)\n\t\t}\n\t\tfor k := i * j; k > j; k -= j {\n\t\t\tn *= 2\n\t\t}\n\t\tshow(@, \"%s loops\", n)\n\t}", T)
		unit("\t{\n\t\tsw := \"\"\n\t\tswitch i + j {\n\t\tcase 5:\n\t\t\tsw += \"five\"\n\t\tcase i * j:\n\t\t\tsw += \"six\"\n\t\t}\n\t\tswitch {\n\t\tcase i-j > i:\n\t\t\tsw += \" wrapped\"\n\t\tcase i<<j == 12:\n\t\t\tsw += \" twelve\"\n\t\t}\n\t\tshow(@, \"%s switch\", sw)\n\t}", T)
		raw("}\n")
		// op-assign, ++ and -- on every kind of place
		for _, lv := range lvalues {
			fn("opassign_" + T + "_" + lv.kind)
			var ps []string
			for _, p := range pairs(t) {
				ps = append(ps, "{"+p[0]+", "+p[1]+"}")
			}
			raw("\tfor _, pr := range [][2]%s{%s} {\n\t\ta, b := pr[0], pr[1]", T, strings.Join(ps, ", "))
			setup := strings.ReplaceAll(lv.setup, "T", T)
			ops := []string{"+=", "-=", "*=", "&=", "|=", "^=", "&^="}
			for _, op := range ops {
				unit("\t\t{\n\t\t\t%s\n\t\t\t%s %s b\n\t\t\tshow(@, \"%s %s %s\", a, b, %s)\n\t\t}", setup, lv.target, op, T, lv.kind, op, lv.read)
			}
			unit("\t\tif b != 0 {\n\t\t\t%s\n\t\t\t%s /= b\n\t\t\tshow(@, \"%s %s /=\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\tif b != 0 {\n\t\t\t%s\n\t\t\t%s %%= b\n\t\t\tshow(@, \"%s %s %%=\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\t{\n\t\t\t%s\n\t\t\t%s <<= uint(b & 3)\n\t\t\tshow(@, \"%s %s <<=\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\t{\n\t\t\t%s\n\t\t\t%s >>= uint8(b & 7)\n\t\t\tshow(@, \"%s %s >>=\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\t{\n\t\t\t%s\n\t\t\t%s++\n\t\t\tshow(@, \"%s %s ++\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\t{\n\t\t\t%s\n\t\t\t%s--\n\t\t\tshow(@, \"%s %s --\", a, b, %s)\n\t\t}", setup, lv.target, T, lv.kind, lv.read)
			unit("\t\t{\n\t\t\t%s\n\t\t\t%s += b * 2\n\t\t\t%s -= %s >> 1\n\t\t\t%s *= %s + b\n\t\t\tshow(@, \"%s %s compound\", a, b, %s)\n\t\t}", setup, lv.target, lv.target, lv.target, lv.target, lv.target, T, lv.kind, lv.read)
			raw("\t}\n}\n")
		}
	}
	for _, T := range []string{"float32", "float64", "F32", "F64"} {
		big, tiny := "1e300", "5e-324"
		if T == "float32" || T == "F32" {
			big, tiny = "1e30", "1e-45"
		}
		fn("float_" + T)
		raw("\tzero := %s(0)\n\tvals := []%s{0, -zero, 1, -1, 0.1, 3, 1.5, %s, -%s, %s, %s(math.Inf(1)), %s(math.Inf(-1)), %s(math.NaN())}\n\tfor _, a := range vals {\n\t\tfor _, b := range vals {", T, T, big, big, tiny, T, T, T)
		unit("\t\t\tshow(@, \"%s + - * /\", a, b, a+b, a-b, a*b, a/b)", T)
		unit("\t\t\tshow(@, \"%s cmp\", a, b, a == b, a != b, a < b, a <= b, a > b, a >= b, a == a, a+b == b+a)", T)
		unit("\t\t\tshow(@, \"%s chain\", a, b, a*b+a, a+b*b, -a, (a+b)/2, a/b*b, a-b-b, a*a*b, viaGen(a*b), viaGen(-a/b))", T)
		unit("\t\t\t{\n\t\t\t\tx, y := a, a\n\t\t\t\tx += b\n\t\t\t\tx *= b\n\t\t\t\ty -= b\n\t\t\t\ty /= b\n\t\t\t\tz := a\n\t\t\t\tz++\n\t\t\t\tw := b\n\t\t\t\tw--\n\t\t\t\tshow(@, \"%s op-assign\", a, b, x, y, z, w)\n\t\t\t}", T)
		unit("\t\t\t{\n\t\t\t\tm := map[%s]int{}\n\t\t\t\tm[a]++\n\t\t\t\tm[b]++\n\t\t\t\tm[a+b]++\n\t\t\t\tsl := []%s{a, b}\n\t\t\t\tsl[0] += sl[1]\n\t\t\t\tsl[1] /= 3\n\t\t\t\tshow(@, \"%s map key and element\", a, b, len(m), sl[0], sl[1])\n\t\t\t}", T, T, T)
		raw("\t\t}\n\t}\n}\n")
	}
	raw("func main() {")
	for _, c := range calls {
		raw("\t%s()", c)
	}
	raw("}")
	fmt.Print(out.String())
	fmt.Fprintln(os.Stderr, "units:", id, "skipped:", len(skip))
}
