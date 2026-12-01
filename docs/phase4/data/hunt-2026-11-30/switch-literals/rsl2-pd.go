package main

import "fmt"

type K int

const big int = 1 << 40
const ubig = 1 << 33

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
	case big:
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
	case 1, ubig:
		return "list"
	}
	return "none"
}

func named(k K) string {
	switch k {
	case 1 << 35:
		return "k35"
	case 2:
		return "two"
	}
	return "none"
}

func fall(n int) string {
	s := ""
	switch n {
	case 1 << 40:
		s += "a"
		fallthrough
	case 3:
		s += "b"
	default:
		s += "d"
	}
	return s
}

func initForm(n int) string {
	switch m := n + 1; m {
	case 1<<32 + 1:
		return "init"
	}
	return "none"
}

func boxed(v any) string {
	switch v {
	case 0x80000000:
		return "int over"
	case uint(0x100000000):
		return "uint over"
	case K(1 << 35):
		return "K"
	case int64(1 << 40):
		return "int64"
	case 5:
		return "five"
	}
	return "none"
}

func i64(n int64) string {
	switch n {
	case 1 << 40:
		return "big64"
	}
	return "none"
}

func main() {
	fmt.Println(plain(0x7fffffff), plain(0x80000000), plain(-0x80000000), plain(-0x80000001), plain(1<<40), plain(7))
	fmt.Println(unsigned(0xffffffff), unsigned(0x100000000), unsigned(1), unsigned(1<<33), unsigned(2))
	fmt.Println(named(1<<35), named(2), named(3), fall(1<<40), fall(3), fall(4), initForm(1<<32), initForm(1))
	fmt.Println(boxed(0x80000000), boxed(uint(0x100000000)), boxed(K(1<<35)), boxed(int64(1<<40)), boxed(5), boxed(int64(0x80000000)), boxed(1<<40))
	fmt.Println(i64(1<<40), i64(1))
}
