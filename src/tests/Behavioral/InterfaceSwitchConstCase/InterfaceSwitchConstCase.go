package main

import "fmt"

type MyInt int

type MyString string

const K = 2            // untyped integer constant
const S = "ess"        // untyped string constant
const F = 0.5          // untyped float constant
const R = 'r'          // untyped rune constant
const T int64 = 7      // typed constant
const M MyInt = 4      // constant of a defined type
const N MyString = "n" // string constant of a defined type

func get(v any) any { return v }

// kinds: one case per untyped constant kind.
func kinds(x any) string {
	switch x {
	case 1:
		return "int"
	case 2.5:
		return "float"
	case 'a':
		return "rune"
	case "a":
		return "string"
	case 1 + 2i:
		return "complex"
	case true:
		return "bool"
	}
	return fmt.Sprintf("none(%T)", x)
}

// named: named constants of each kind, typed and defined-type constants.
func named(x any) string {
	switch x {
	case K:
		return "K"
	case S:
		return "S"
	case F:
		return "F"
	case R:
		return "R"
	case T:
		return "T"
	case M:
		return "M"
	case N:
		return "N"
	case MyInt(9):
		return "MyInt(9)"
	}
	return fmt.Sprintf("none(%T)", x)
}

// exprs: constant expressions, which take their default type.
func exprs(x any) string {
	switch x {
	case 1 + 1:
		return "1+1"
	case 1 << 3:
		return "1<<3"
	case -1:
		return "-1"
	case 2 * K:
		return "2*K"
	case "a" + "b":
		return "a+b"
	case S + "!":
		return "S+!"
	case 'a' + 1:
		return "'a'+1"
	case 1.0 / 4:
		return "1.0/4"
	}
	return fmt.Sprintf("none(%T)", x)
}

// multi: multi-value and mixed-kind clauses.
func multi(x any) string {
	switch x {
	case 10, 11, 12:
		return "10-12"
	case 20, "twenty", 20.5, false:
		return "mixed"
	case "x", "y":
		return "x|y"
	}
	return fmt.Sprintf("none(%T)", x)
}

// Default first, in the middle and last.
func defaultFirst(x any) string {
	switch x {
	default:
		return "default"
	case 1:
		return "one"
	case "a":
		return "a"
	}
}

func defaultMiddle(x any) string {
	switch x {
	case 1:
		return "one"
	default:
		return "default"
	case "a":
		return "a"
	}
}

func defaultLast(x any) string {
	switch x {
	case 1:
		return "one"
	case "a":
		return "a"
	default:
		return "default"
	}
}

// fall: fallthrough between untyped constant cases.
func fall(x any) string {
	out := ""
	switch x {
	case 1:
		out += "one,"
		fallthrough
	case "a":
		out += "a,"
		fallthrough
	case 2.5:
		out += "2.5,"
	case 3:
		out += "three,"
	default:
		out += "default,"
	}
	return out
}

// call: the tag is a call.
func call(x any) string {
	switch get(x) {
	case 1:
		return "one"
	case "a":
		return "a"
	case 1 + 1:
		return "two"
	}
	return "none"
}

// typed: typed labels, the near misses that already match.
func typed(x any) string {
	switch x {
	case int8(1):
		return "int8"
	case int16(1):
		return "int16"
	case int32(1):
		return "int32"
	case int64(1):
		return "int64"
	case uint(1):
		return "uint"
	case uint8(1):
		return "uint8"
	case uint16(1):
		return "uint16"
	case uint32(1):
		return "uint32"
	case uint64(1):
		return "uint64"
	case uintptr(1):
		return "uintptr"
	case float32(1):
		return "float32"
	case float64(1):
		return "float64"
	case int(1):
		return "int"
	case MyString("a"):
		return "MyString"
	case string("a"):
		return "string"
	case nil:
		return "nil"
	}
	return fmt.Sprintf("none(%T)", x)
}

// tagless: a switch with no tag compares an interface with untyped constants in its case conditions.
func tagless(y any) string {
	switch {
	case y == 2:
		return "y==2"
	case y == -1:
		return "y==-1"
	case y == "s":
		return "y==s"
	case y == K:
		return "y==K"
	case y != 0 && y == 2.5:
		return "y==2.5"
	case 3 == y:
		return "3==y"
	}
	return fmt.Sprintf("none(%T)", y)
}

// ifs: the same comparisons outside a switch, which already match.
func ifs(y any) string {
	if y == 2 {
		return "y==2"
	}
	if y == "s" {
		return "y==s"
	}
	if y != 0 {
		return "y!=0"
	}
	return "y==0"
}

func main() {
	// An untyped 1 is an int: it matches int(1) and nothing else.
	widths := []any{1, int8(1), int16(1), int32(1), int64(1), uint(1), uint8(1), uint16(1), uint32(1), uint64(1),
		uintptr(1), float32(1), float64(1), MyInt(1)}

	fmt.Println("kinds")
	for _, x := range append(widths, 2.5, float32(2.5), 'a', byte('a'), "a", MyString("a"), 1+2i, complex64(1+2i), true, nil) {
		fmt.Printf("  %T %v -> %s\n", x, x, kinds(x))
	}

	fmt.Println("named")
	for _, x := range []any{2, int64(2), "ess", MyString("ess"), 0.5, float32(0.5), 'r', int64(7), 7, MyInt(4), 4,
		MyString("n"), "n", MyInt(9), 9} {
		fmt.Printf("  %T %v -> %s\n", x, x, named(x))
	}

	fmt.Println("exprs")
	for _, x := range []any{2, 8, -1, 4, "ab", "ess!", 'b', 98, 0.25, int64(2), uint8(8)} {
		fmt.Printf("  %T %v -> %s\n", x, x, exprs(x))
	}

	fmt.Println("multi")
	for _, x := range []any{10, 12, int16(11), 20, "twenty", 20.5, false, "y", MyString("x"), 13} {
		fmt.Printf("  %T %v -> %s\n", x, x, multi(x))
	}

	fmt.Println("default")
	for _, x := range []any{1, "a", int64(1), MyString("a"), nil} {
		fmt.Printf("  %T %v -> %s %s %s\n", x, x, defaultFirst(x), defaultMiddle(x), defaultLast(x))
	}

	fmt.Println("fall")
	for _, x := range []any{1, "a", 2.5, 3, int64(1), "b"} {
		fmt.Printf("  %T %v -> %s\n", x, x, fall(x))
	}

	fmt.Println("call")
	for _, x := range []any{1, "a", 2, int32(1), MyString("a")} {
		fmt.Printf("  %T %v -> %s\n", x, x, call(x))
	}

	fmt.Println("typed")
	for _, x := range append(widths, "a", MyString("a"), nil) {
		fmt.Printf("  %T %v -> %s\n", x, x, typed(x))
	}

	// Relational operators between untyped string constants (C2), and their == / != near misses.
	fmt.Println("strings")
	fmt.Println(" ", "a" < "b", "b" >= "a", "ab" > "b", "b" <= "ab", "" < "a")
	fmt.Println(" ", S < "f", S+"x" > "ess", ("a"+"b") < "ac", N < "o")
	fmt.Println(" ", "a" == "a", "a" != "a", "ab" == "a"+"b", S == "ess", "é" > "z")
	fmt.Println(" ", "ab"[:1] == "a", "ab"[:1] != "a", "ab"[1:] < "c", "abc"[:2] >= "ab")

	fmt.Println("tagless")
	for _, y := range []any{2, int32(2), -1, "s", MyString("s"), 2.5, float32(2.5), 3, int8(3), 0, nil} {
		fmt.Printf("  %T %v -> %s %s\n", y, y, tagless(y), ifs(y))
	}

	// A string literal holding a raw U+2028 or U+2029 (C5).
	fmt.Println("separators")
	ls, ps := " ", " "
	fmt.Println(" ", len(ls), len(ps), ls == "\u2028", ps == "\u2029", []byte("a b c"))
	nel, lr := "xy", ' '
	raw := `p q r`
	fmt.Println(" ", len(nel), nel == "x\u0085y", lr == '\u2028', len(raw), raw == "p\u2028q\u2029r")

	// P3's probe (023821Z): a shift, a hex literal, named untyped integer and float labels.
	fmt.Println("pick")
	for _, v := range []any{1, 2, -1, 1024, 16, 3, 0.25, int32(1), int64(3), uint8(16), float32(0.25), "x"} {
		fmt.Printf("  %T %v -> %s\n", v, v, pick(v))
	}

	// P3's early read: labels beyond 32 bits, literal and named (NITs 1 and 3).
	fmt.Println("wide")
	for _, v := range []any{1 << 31, int64(1 << 31), uint32(1 << 31), Big + 1, int64(Big + 1), -1 << 33, 1} {
		fmt.Printf("  %T %v -> %s\n", v, v, wide(v))
	}

	// P3's fold read (090833Z): a PLAIN int and uint switch, all constant, with labels beyond 32 bits.
	fmt.Println("plain")
	for _, n := range []int{0x7fffffff, 0x80000000, -0x80000000, -0x80000001, 1 << 40, 7} {
		fmt.Println(" ", n, plain(n))
	}
	for _, u := range []uint{0xffffffff, 0x100000000, 1, 1 << 33, 2} {
		fmt.Println(" ", u, unsigned(u))
	}

	// Every label a plain literal: the switch stays a C# constant switch, so only the all-constant path's screen
	// can take a label beyond 32 bits out of it.
	for _, n := range []int{0x7fffffff, 0x80000000, 0x100000001, 3} {
		fmt.Println(" ", n, edge(n))
	}
	for _, u := range []uint{0xffffffff, 0x100000000, 3} {
		fmt.Println(" ", u, edgeU(u))
	}

	interfaceLabels()
}

const big = 3       // untyped integer constant
const quarter = .25 // untyped float constant

func pick(v any) string {
	switch v {
	case 1, 2:
		return "small"
	case -1:
		return "minus one"
	case 1 << 10:
		return "kilo"
	case 0x10:
		return "sixteen"
	case big:
		return "big"
	case quarter:
		return "quarter"
	}
	return "other"
}

const Big = 1 << 40 // untyped integer constant beyond 32 bits

func wide(v any) string {
	switch v {
	case 0x80000000:
		return "2^31"
	case Big + 1:
		return "Big+1"
	case -1 << 33:
		return "-2^33"
	}
	return "other" // a line comment holding a raw line separator: it ends no line in Go (NIT 2)
}

const bigInt int = 1 << 40 // typed constant beyond 32 bits

func plain(n int) string {
	switch n {
	case 0x7fffffff:
		return "max32"
	case 0x80000000:
		return "over"
	case -0x80000000:
		return "min32"
	case -0x80000001:
		return "under"
	case bigInt:
		return "big"
	}
	return "none"
}

func unsigned(u uint) string {
	switch u {
	case 0xffffffff:
		return "max32"
	case 0x100000000:
		return "over"
	case 1, 1 << 33:
		return "list"
	}
	return "none"
}

func edge(n int) string {
	switch n {
	case 0x7fffffff:
		return "max32"
	case 0x80000000:
		return "over"
	case 0x100000001:
		return "over32"
	}
	return "none"
}

func edgeU(u uint) string {
	switch u {
	case 0xffffffff:
		return "max32"
	case 0x100000000:
		return "over"
	}
	return "none"
}

// A concrete tag beside labels of an interface type (goja's builtin_function.go): the label's dynamic type and value
// decide, as in `f == zero`.
type number interface{ sign() int }

type real float64

func (f real) sign() int { return int(f) }

type count int

func (c count) sign() int { return int(c) }

type pair struct{ a, b int }

func (p *pair) sign() int { return p.a }

var (
	zero   number = real(0)
	three  number = count(3)
	shared        = &pair{1, 2}
	first  number = shared
	none   number = (*pair)(nil)
	empty  number
	word   any = "three"
	width  any = int64(3)
)

func label(name string) number {
	fmt.Print(name, " ")

	if name == "zero" {
		return zero
	}

	return three
}

func realTag(f real) string {
	switch f {
	case three:
		return "three"
	case zero:
		return "zero"
	default:
		return "other"
	}
}

func countTag(c count) string {
	switch c {
	case zero, empty:
		return "zero or empty"
	case 7, three:
		return "seven or three"
	}

	return "other"
}

func pointerTag(p *pair) string {
	switch p {
	case first:
		return "first"
	case none:
		return "none"
	case empty:
		return "empty"
	}

	return "other"
}

func otherTags(s string, i int, w int64) (out string) {
	switch s {
	case width:
		out += "width "
	case word:
		out += "word "
	default:
		out += "other "
	}

	switch i {
	case width:
		out += "width "
	default:
		out += "other "
	}

	switch w {
	case word:
		out += "word"
	case width:
		out += "width"
		fallthrough
	case 4:
		out += " four"
	}

	return out
}

func interfaceLabels() {
	fmt.Println(realTag(0), realTag(3), realTag(1))
	fmt.Println(countTag(0), countTag(3), countTag(7), countTag(1))
	fmt.Println(pointerTag(shared), pointerTag(nil), pointerTag(&pair{1, 2}))
	fmt.Println(otherTags("three", 3, 3))
	fmt.Println(otherTags("four", 4, 4))

	switch count(3) {
	case label("zero"):
		fmt.Println("zero")
	case label("three"):
		fmt.Println("three")
	case label("never"):
		fmt.Println("never")
	}
}
