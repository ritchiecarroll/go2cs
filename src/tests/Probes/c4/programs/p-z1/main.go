package main

import "fmt"

type B uint8
type I int32

const (
	neg  = -5
	negT = int32(-5)
	bm B = 0xf0
	mx   = ^uint8(0)
	al   = 16
)

func p(v ...any) { fmt.Println(v...) }

func main() {
	n, u, i32, i64, u8, u32, b, f := 5, uint(5), int32(5), int64(5), uint8(5), uint32(5), B(5), 2.5
	p(n&neg, neg&n, n|neg, n^neg, n&^neg, i32&negT, i32|-1, i32^-1, i32&^-2, i64&-8, i64|-8, i64&^-8)
	p(n*-1, n/-2, n%-3, n - -3, n+-3, - -n, -(-n), - - -n, +n, ^-n, -^n, ^^n, !(n > 3) == false)
	p(-3*n, -3/2*n, -3%2, 7*-2, 7/-2, 7%-2, -7/-2, -7%-2, 3 - -4, 3+-4, - -3, -(-3), ^-3, -^3, ^0&7, ^7&0xff, -3<<2, -3>>1, -(3 << 2), 1<<3|-8)
	p((n+al-1)&^(al-1), (n+al-1)&-al, n&(al-1), n & ^(al-1), -n&(al-1), (n+7)&^7, (n+7)>>3<<3)
	p(u8&^0xf|0x80, u8|1<<7, u8&(1<<2), ^u8&0xf, u8<<4|u8>>4, u8^0xff, -u8, u8-6, u8&mx, mx-u8, mx>>1)
	p(u32&-(u32), u32<<31, u32<<27|u32>>5, ^u32>>28, u&-u, u&^(1<<63), u|1<<63, ^u>>60, -u32>>30)
	p(b|bm, b&bm == 0, b&^bm, ^b, bm>>4, ^bm, b<<5, -b, I(-3)&3, I(n)*-1, I(-7)/2, -I(1)<<31)
	p(f*-1, -f, - -f, f-(-1), 1/-f, -1/f, -1.5*f, 2*-1.5, -0.0, 1-2.5, 3/2*f, f/2*3, float32(f)/3, 7/2.0-1, -7.0/2)
	p(n<<1+1, n<<(1+1), n+1<<2, n*2+1<<1, 1+n<<2|1, n&3+1, n&(3+1), n|1+2, n^3*2, n-1&3, n>>1-1+1, 10-n-2, 10-(n-2), 100/n/2, 100/(n/2), 100/n*2, n%3*2, 2*n%3, n == 5 && n&1 == 1 || n < 0)
	p(uint8(n)<<7, uint8(n<<7), uint8(n)<<7>>7, int8(n)<<6, int8(n<<6), int16(n)*-7000*2, uint16(n)*0x7fff, int32(n)*1000000000, uint32(n)*3000000000&0xffff0000)
	var s uint = 3
	p(-1<<s, 1<<s-1, -(1 << s), ^(1<<s - 1), ^0<<s, 0xff>>s, -8>>s, int8(-128)>>s, uint8(0x80)>>s|1, 1<<s<<s, n>>s<<s, int64(-1)<<60>>s)
	x := []int{-1 * 2, -1 - 1, -(1 + 1), - -2, +3, ^1, -1 << 4, 'a' - 'b', -'a', 1 - -1, 5 - 2*-3}
	p(x, len(x)-1&^1, x[len(x)-1], x[-1+2], x[len(x)+-2], x[1:len(x)-8+1])
	m := map[int]string{-1: "neg", -2 + 1 + 5: "four", ^5: "inv"}
	p(m[-1], m[4], m[-6], len(m))
	const big = -1 << 62
	p(big, -big, big>>60, big/-4, big-1, uint64(-(big + 1)), -9223372036854775808, 0x7fffffffffffffff, -0x8000000000000000)
	switch n - 10 {
	case -5:
		p("minus five")
	}
	for i := -2; i <= -neg-3; i++ {
		fmt.Print(i, i&1, i>>1, i/2, i%2, " ")
	}
	p()
	n ^= -1
	n &= -2
	n |= -100
	i32 -= -7
	i32 *= -1
	i32 >>= 1
	u8 -= 10
	u8 ^= 1 << 7
	i64 = -i64 * -i64
	p(n, i32, u8, i64)
	var i8 int8 = -128
	p(-i8, i8-1, i8/-1, i8*-1, -(i8 + 1), i8>>7, i8&0x7f, int(i8)&0xff, uint8(i8), i8 == -128, -128 == i8, i8|1, i8^-1)
	p(3-1-1, 2-(3-4), 8/4/2, 8/(4/2), 2*3%4, 2*(3%4), 1<<2<<3, 1<<(2<<1), 7&^3&^4, 6|1&2, (6|1)&2, 5&6^3|8, !true != true, 1 == 1 == true)
	p(complex(1, -1)*-1, -complex(1, 2), real(-2i*2i), 3-2i, -1i, 2i*-1)
	r := 'z'
	p(r-'a', 'a'-r, -r, r&-2, string(r-25), r-'0' > 9, '9'-'0'+1, uint8(r-'a')+'A', r|0x20 == r)
	ok := -n > 0 == true
	p(ok, n < -1, n > -200, -n-1, -(n)+1, n - -n, -n*-n > 0)
	arr := [...]string{al/4 - 3: "one", 0: "zero"}
	p(arr, len(arr), [-neg]int{}, len([al - 12]bool{}))
}
