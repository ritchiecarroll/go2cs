package main

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"time"
)

type Celsius float64
type Fahrenheit float64
type Bytes int64
type Percent float32
type ID uint32

const (
	_        = iota
	K  Bytes = 1 << (10 * iota)
	M
	G
)
const (
	a0 = iota * 1.5
	a1
	a2
	a3 = "s"
	a4
	a5 = iota
)
const (
	Freeze Celsius = 0
	Boil   Celsius = 100
	Ratio          = 9 / 5.0
	IntDiv         = 9 / 5
	Mixed          = 9 / 5 * 1.0
	Third          = 1.0 / 3
	Big            = 1 << 100
	Small          = Big >> 98
	Avogadro       = 6.02214076e23
	Day            = 24 * time.Hour
	Week           = 7 * Day
	Rune           = 'a' + 1
	Mask           = ^uint32(0)
	Neg            = -5 % 3
)

func CToF(c Celsius) Fahrenheit { return Fahrenheit(c*9/5 + 32) }
func (b Bytes) String() string {
	switch {
	case b >= G:
		return fmt.Sprintf("%.1fGB", float64(b)/float64(G))
	case b >= M:
		return fmt.Sprintf("%.1fMB", float64(b)/float64(M))
	}
	return strconv.FormatInt(int64(b), 10) + "B"
}
func hash(s string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}
func avg(xs ...int) float64 {
	t := 0
	for _, x := range xs {
		t += x
	}
	return float64(t) / float64(len(xs))
}
func isPrime(n int) bool {
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return n > 1
}
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func pow(x float64, n int) float64 {
	r := 1.0
	for ; n > 0; n >>= 1 {
		if n&1 == 1 {
			r *= x
		}
		x *= x
	}
	return r
}

func main() {
	fmt.Println(CToF(Boil), CToF(-40), CToF(36.6), Celsius(1)/3, Ratio, IntDiv, Mixed, Third, Small)
	fmt.Println(a0, a1, a2, a3, a4, a5, K, 3*M/2, G+G/2, Bytes(1536), Avogadro, Week, Day.Hours(), Rune, Mask, Neg)
	fmt.Printf("%T %T %T %T %v\n", Rune, Ratio, IntDiv, Day, string(rune(Rune)))
	n := 7
	fmt.Println(n/2, -n/2, n%3, -n%3, n/2*2.0, float64(n)/2, float64(n/2), 10/4, 10/4.0, 10.0/4, 1/2+1/2.0)
	fmt.Println(n<<3|1, n&^2, ^n, -n>>1, uint8(n)<<6, 1<<n, 1<<uint(n)>>1, n^3)
	var f32 float32 = 0.1
	var sum32 float32
	for i := 0; i < 10; i++ {
		sum32 += f32
	}
	fmt.Println(sum32, sum32 == 1, f32*3, float64(f32), f32+0.2, f32 == 0.1, float64(f32) == 0.1)
	x := 0.1
	fmt.Println(x*3, x+0.2, x*3 == 0.3, 0.1*3 == 0.3, 1-0.9, x/3, x*1e20, 2.5e-8*x, 100*1.1, n*100/3)
	var i8 int8 = -128
	var u uint = 3
	var u8 uint8 = 200
	var i16 int16 = math.MaxInt16
	var i32 int32 = math.MaxInt32
	var i64 int64 = math.MaxInt64
	i16++
	i32 *= 2
	i64 += 2
	fmt.Println(-i8, i8/-1, i8-1, u-4 > 0, u8+100, u8*2, i16, i32, i64, uint16(i32), int8(u8), uint32(1<<32-1)+uint32(n)/7)
	fmt.Println(int(39.9*x), int(-3.99+x-x), int64(2.5*float64(n)), uint8(int(x*10)+255), int(float32(16777217)), math.Round(-2.5), math.Floor(-2.5), math.Trunc(2.7), math.RoundToEven(2.5))
	fmt.Println(hash("hello"), hash(""), bits.OnesCount(255), bits.LeadingZeros32(1), bits.RotateLeft8(0x81, 1), bits.Len(1023))
	fmt.Println(avg(1, 2, 4), avg(), isPrime(97), gcd(84, 36), pow(1.1, 10), math.Pow(2, 0.5), math.Hypot(3, 4))
	fmt.Println(math.MaxUint64/uint64(n), uint64(math.MaxUint64), math.MinInt64, math.MaxFloat32, math.SmallestNonzeroFloat64, math.E)
	r := 2.5
	fmt.Printf("%.3f %.0f %.0f %.0f %5.1f|%-7.2f|%07.2f %+d %x %X %b %o %#x %#o %e %G\n", math.Pi*r*r, 0.5, 1.5, 2.5, r, r, -r, 5, 255, 255, 5, 8, 255, 8, 123456.789, 1e-10)
	fmt.Println(4/3*math.Pi*r*r*r, 4.0/3.0*math.Pi*math.Pow(r, 3), 1e100, 1e20, 100000000.0, 0.00001, 12345678.9, float32(16777216.0), float32(3.4e38))
	rate := Percent(12.5)
	fmt.Println(rate/100, 200*rate/100, ID(n)-9, ID(n)<<31<<1)
	price, qty := 19.99, 3
	fmt.Printf("%.2f %v %v\n", price*float64(qty), price*float64(qty), int(price*100)*qty)
	hours := 1.5
	fmt.Println(time.Duration(hours*float64(time.Hour)), time.Duration(n)*100*time.Millisecond, 3*time.Second/2, time.Duration(1234567890), time.Minute.Seconds(), int(Day/time.Minute), Day/7)
	z := 0.0
	fmt.Println(1/z, -1/z, z/z, math.IsNaN(z/z), z/z == z/z, math.Inf(1) > math.MaxFloat64, -z, 1/(-z), math.Copysign(0, -1))
	fac := big.NewInt(1)
	for i := int64(1); i <= 30; i++ {
		fac.Mul(fac, big.NewInt(i))
	}
	fmt.Println(fac, new(big.Int).Exp(big.NewInt(2), big.NewInt(100), nil), big.NewRat(3, 6), fac.Cmp(big.NewInt(5)))
	c := complex(1, 2)
	fmt.Println(c*c, real(c), imag(c), c == 1+2i, c/2i)
	fmt.Println('a'+1, 'a'-'A', "x"+string('y'), byte('0'+n), '7'-'0', "0123"[n%4]-'0', 'a' < 'b')
	fmt.Println(strconv.Itoa(n*n), strconv.FormatFloat(1.0/3, 'f', 4, 64), strconv.FormatFloat(1e21, 'g', -1, 64), strconv.FormatFloat(0.1, 'e', 3, 32), strconv.FormatInt(255, 2))
	var total float64
	for _, v := range []float64{0.1, 0.2, 0.3, 0.4} {
		total += v * 1.1
	}
	fmt.Println(total, total/4, math.Ceil(total*100)/100, total*100/100 == total, math.Mod(7.5, 2), math.Cbrt(27), math.Log(10), math.Exp(1), math.Sin(1), math.Atan2(1, 2))
	bal := 1000.0
	for y := 1; y <= 3; y++ {
		bal *= 1 + 5.0/100
		fmt.Printf("%d %.2f %v; ", y, bal, bal)
	}
	fmt.Println()
	const cents = 0.07 * 100
	const d1, d2 = 5.0, 5.0 / 2
	arr := [int(d1)]int{4: 1}
	fmt.Println(cents, len(arr), arr[2.0], arr[int(d1)-1], d2, n*2.0, 1<<3.0, float32(cents))
	var fl float64 = 3
	fl /= 2
	fl++
	fl -= 1 / 2
	fl += 1 / 2.
	n /= 2
	n <<= 2.0
	fmt.Println(fl, n, min(n, 2.5*2), max(1.5, 2), math.MaxInt32*2, uint8(255)&0x0f|0x30)
}
