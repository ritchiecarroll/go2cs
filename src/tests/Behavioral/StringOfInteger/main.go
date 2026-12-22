package main

import "fmt"

type (
	wide   int64
	uwide  uint64
	text   string
	letter byte
)

const k uint64 = 'k'

func next() uint { return 'n' }

// string(i) of any integer is the UTF-8 text of that code point, and U+FFFD when it is not one.
func main() {
	i8, i16, i32, i64, i := int8('a'), int16('b'), int32('c'), int64('d'), int('e')
	fmt.Println(string(i8), string(i16), string(i32), string(i64), string(i))
	u8, u16, u32, u64, u, p := uint8('f'), uint16('g'), uint32('h'), uint64('i'), uint('j'), uintptr('m')
	fmt.Println(string(u8), string(u16), string(u32), string(u64), string(u), string(p), string(k), string(next()))
	fmt.Println(string(u64+1), string(u*1+2), string(wide(65)), string(uwide(66)), string(letter(200)), text(u64), text(uwide(67)+1), text(i64))

	// Wider than a rune: not the low 32 bits.
	i64 += 1 << 32
	i += 1 << 40
	u32 += 1 << 31
	u64 += 1 << 63
	u += 1 << 32
	fmt.Printf("%q %q %q %q %q\n", string(i64), string(i), string(u32), string(u64), string(u))
	fmt.Printf("%q %q %q %q\n", string(wide(i64)), string(uwide(u64)), text(u64), text(i64))
	fmt.Printf("%q %q %q %q\n", string(rune(-1)), string(int64(-1)), string(rune(0xD800)), string(rune(0x10FFFF)+1))
	fmt.Println(string(i64) == "\uFFFD", "x"+string(u64)+"y", len(string(uint64(0x20AC))), []byte(string(uint(233))))

	s := ""
	for _, r := range []uint64{0x48, 0xE9, 0x4E16, 0x1F600} {
		s += string(r)
	}
	fmt.Println(s, len(s))
}
