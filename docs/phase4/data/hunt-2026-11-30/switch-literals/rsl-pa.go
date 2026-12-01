package main

import "fmt"

type MyI int

const (
	K        = 7
	TK int64 = 8
	MK MyI   = 9
	F        = 2.5
	S        = "s"
	Big      = 1 << 40
)

func wide(v any) string {
	switch v {
	case 1 << 40:
		return "2^40"
	case Big + 1:
		return "big+1"
	case -1 << 33:
		return "-2^33"
	case 0x7fffffff:
		return "maxint32"
	case 0x80000000:
		return "2^31"
	}
	return "none"
}

func typed(v any) string {
	switch v {
	case TK:
		return "int64 8"
	case MK:
		return "MyI 9"
	case int8(1):
		return "int8 1"
	case uint(2):
		return "uint 2"
	case K:
		return "int 7"
	case 'a':
		return "rune a"
	case 97:
		return "int 97"
	case F:
		return "float 2.5"
	case 1.0:
		return "float 1"
	case true:
		return "true"
	case S, "t":
		return "string"
	case nil:
		return "nil"
	}
	return "none"
}

func mixed(v any, w any) string {
	switch v {
	case 3, w:
		return "3 or w"
	case "x" + "y":
		return "xy"
	}
	return "none"
}

func tagless(y any) string {
	switch {
	case y == 1<<40:
		return "2^40"
	case y == "a":
		return "a"
	case y != 2 && y == 2.0:
		return "2.0"
	case y == 'x':
		return "x"
	}
	return "none"
}

func main() {
	fmt.Println(wide(1<<40), wide(int64(1<<40)), wide(Big+1), wide(-1<<33), wide(0x7fffffff), wide(0x80000000), wide(int32(0x7fffffff)))
	fmt.Println(typed(int64(8)), typed(8), typed(MyI(9)), typed(9), typed(int8(1)), typed(1), typed(uint(2)), typed(7), typed(int64(7)))
	fmt.Println(typed('a'), typed(97), typed(2.5), typed(float32(2.5)), typed(1.0), typed(true), typed("s"), typed("t"), typed(nil))
	fmt.Println(mixed(3, nil), mixed(int8(3), int8(3)), mixed("xy", nil), mixed(3.0, 3.0))
	fmt.Println(tagless(1<<40), tagless("a"), tagless(2.0), tagless(2), tagless('x'), tagless(int32(120)), tagless(120))
	fmt.Println("a" < "b", "ab" == "a"+"b", "b" <= "a", "x"+"y" != "xy")
}
