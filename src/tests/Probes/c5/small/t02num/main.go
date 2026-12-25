// Numeric programs: matrices, statistics, integration, primes, fixed point money, overflow, bit tricks.
package main

import (
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"sort"
	"strings"
)

type Matrix [][]float64
type Vec []float64
type Mat3 [3][3]float64
type Money int64
type Percent float32
type Celsius float64
type Fahrenheit float64
type Temp interface{ ~float64 }
type Poly []complex128

const (
	Cent     Money   = 1
	Dollar           = 100 * Cent
	Tau              = 2 * math.Pi
	eps              = 1e-9
	golden           = 1.61803398874989484820458683436563811772030917980576286213544862
	Big              = 1 << 100
	Small            = Big >> 99
	Boil     Celsius = 100
	avogadro         = 6.02214076e23
	light            = 299_792_458
	planck           = 6.62607015e-34
	maxU8            = ^uint8(0)
	minI             = -1 << 63
)

var ErrSingular = errors.New("singular")

func New(r, c int, vs ...float64) Matrix {
	m := make(Matrix, r)
	flat := make([]float64, r*c)
	copy(flat, vs)
	for i := range m {
		m[i], flat = flat[:c:c], flat[c:]
	}
	return m
}
func (m Matrix) Dims() (r, c int) { return len(m), len(m[0]) }
func (m Matrix) Mul(o Matrix) Matrix {
	r, n := m.Dims()
	_, c := o.Dims()
	out := New(r, c)
	for i := range r {
		for j := range c {
			for k := range n {
				out[i][j] += m[i][k] * o[k][j]
			}
		}
	}
	return out
}
func (m Matrix) T() Matrix {
	r, c := m.Dims()
	t := New(c, r)
	for i, row := range m {
		for j := range row {
			t[j][i] = row[j]
		}
	}
	return t
}
func (m Matrix) Det() (det float64, err error) {
	n, c := m.Dims()
	if n != c {
		return math.NaN(), fmt.Errorf("det of %dx%d", n, c)
	}
	a := New(n, n)
	for i := range a {
		copy(a[i], m[i])
	}
	det = 1
	for i := 0; i < n; i++ {
		p := i
		for k := i + 1; k < n; k++ {
			if math.Abs(a[k][i]) > math.Abs(a[p][i]) {
				p = k
			}
		}
		if math.Abs(a[p][i]) < eps {
			return 0, ErrSingular
		}
		if p != i {
			a[p], a[i] = a[i], a[p]
			det = -det
		}
		det *= a[i][i]
		for k := i + 1; k < n; k++ {
			f := a[k][i] / a[i][i]
			for j := i; j < n; j++ {
				a[k][j] -= f * a[i][j]
			}
		}
	}
	return
}
func (m Matrix) String() string {
	var sb strings.Builder
	for _, r := range m {
		for j, v := range r {
			if j > 0 {
				sb.WriteByte(' ')
			}
			fmt.Fprintf(&sb, "%5.2f", v)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
func Identity() (m Mat3) {
	for i := range m {
		m[i][i] = 1
	}
	return
}
func (m *Mat3) Scale(k float64) {
	for i := range m {
		for j := range m[i] {
			m[i][j] *= k
		}
	}
}
func (m Mat3) Trace() (t float64) {
	for i, r := range m {
		t += r[i]
	}
	return
}

func Integrate(f func(float64) float64, a, b float64, n int) float64 {
	h := (b - a) / float64(n)
	s := f(a) + f(b)
	for i := 1; i < n; i++ {
		s += f(a+float64(i)*h) * float64(2+i%2*2)
	}
	return s * h / 3
}
func Newton(f, df func(float64) float64, x float64) (float64, int) {
	for i := 0; ; i++ {
		d := f(x) / df(x)
		if x -= d; math.Abs(d) < eps || i > 100 {
			return x, i
		}
	}
}
func Stats[T ~int | ~float64](xs ...T) (mean, sd, med float64) {
	if len(xs) == 0 {
		return math.NaN(), 0, 0
	}
	for _, x := range xs {
		mean += float64(x)
	}
	mean /= float64(len(xs))
	for _, x := range xs {
		sd += math.Pow(float64(x)-mean, 2)
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	if n := len(s); n%2 == 1 {
		med = float64(s[n/2])
	} else {
		med = float64(s[n/2-1]+s[n/2]) / 2
	}
	return mean, math.Sqrt(sd / float64(len(xs))), med
}
func (m Money) String() string {
	sign := ""
	if m < 0 {
		sign, m = "-", -m
	}
	return fmt.Sprintf("%s$%d.%02d", sign, m/Dollar, m%Dollar)
}
func (m Money) Split(n int) (parts []Money) {
	q, r := m/Money(n), int(m%Money(n))
	for i := 0; i < n; i++ {
		p := q
		if i < r {
			p++
		}
		parts = append(parts, p)
	}
	return
}
func (m Money) Tax(p Percent) Money { return Money(math.Round(float64(m) * float64(p) / 100)) }
func ToF(c Celsius) Fahrenheit      { return Fahrenheit(c*9/5 + 32) }
func Avg[T Temp](ts ...T) (a T) {
	for _, t := range ts {
		a += t / T(len(ts))
	}
	return
}
func (p Poly) At(x complex128) (y complex128) {
	for _, c := range slices.Backward(p) {
		y = y*x + c
	}
	return
}
func Primes(n int) (ps []int) {
	comp := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		if !comp[i] {
			ps = append(ps, i)
			for j := i * i; j <= n; j += i {
				comp[j] = true
			}
		}
	}
	return
}
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
func powmod(b, e, m uint64) (r uint64) {
	for r = 1; e > 0; e >>= 1 {
		if e&1 != 0 {
			r = r * b % m
		}
		b = b * b % m
	}
	return
}
func isqrt(n uint) uint {
	if n < 2 {
		return n
	}
	x := n / 2
	for y := (x + n/x) / 2; y < x; y = (x + n/x) / 2 {
		x = y
	}
	return x
}
func collatz(n int, memo map[int]int) int {
	if n == 1 {
		return 1
	}
	if v, ok := memo[n]; ok {
		return v
	}
	next := n / 2
	if n&1 == 1 {
		next = 3*n + 1
	}
	memo[n] = 1 + collatz(next, memo)
	return memo[n]
}

func main() {
	a := New(2, 3, 1, 2, 3, 4, 5, 6)
	fmt.Print(a.Mul(a.T()), a.T())
	d, err := New(3, 3, 2, 0, 1, 1, 3, 2, 1, 1, 1).Det()
	fmt.Printf("%.4f %v\n", d, err)
	_, err = New(2, 2, 1, 2, 2, 4).Det()
	fmt.Println(err, errors.Is(err, ErrSingular))
	fmt.Println(a.Det())
	id := Identity()
	cp := id
	cp.Scale(2.5)
	fmt.Println(id.Trace(), cp.Trace(), cp[1], id == Identity(), cp == id)
	fmt.Printf("%.10f %.6f\n", Integrate(math.Sin, 0, math.Pi, 100), Integrate(func(x float64) float64 { return 1 / (1 + x*x) }, 0, 1, 50)*4)
	r, n := Newton(func(x float64) float64 { return x*x - 2 }, func(x float64) float64 { return 2 * x }, 1)
	fmt.Println(r, n, math.Abs(r-math.Sqrt2) < eps)
	fmt.Println(Stats(1, 2, 3, 4))
	fmt.Println(Stats(2.5, 3.5, 10))
	fmt.Println(Stats[int]())
	price := 19*Dollar + 99*Cent
	fmt.Println(price, price.Split(3), price.Tax(8.25), -price/2, price*3, Money(5), 10*Dollar%3)
	fmt.Println(ToF(Boil), ToF(-40), Avg(Celsius(10), 20, 33), Avg[Fahrenheit](), Boil/3)
	fmt.Println(Poly{1, 0, 1}.At(1i), Poly{complex(1, 2), 3}.At(2), cmplx.Abs(3+4i), cmplx.Sqrt(-1), real(cmplx.Exp(1i*math.Pi)))
	ps := Primes(60)
	fmt.Println(ps, len(Primes(10000)), sort.SearchInts(ps, 31), gcd(84, -36), powmod(3, 200, 1_000_007), isqrt(1<<62-1))
	best, arg := 0, 0
	memo := map[int]int{}
	for i := 1; i < 10000; i++ {
		if c := collatz(i, memo); c > best {
			best, arg = c, i
		}
	}
	fmt.Println(best, arg, len(memo) > 10000)
	var u8 uint8 = 250
	var i8 int8 = 127
	var i32 int32 = math.MaxInt32
	var u uint = 0
	u8 += 10
	i8++
	i32 += 2
	u--
	fmt.Println(u8, i8, i32, u, u8-20, -i8, uint8(int(u8)-100), int8(u8+200), uint32(i32), int64(minI), maxU8)
	fmt.Println(Small, golden*golden-golden, Big/(1<<98), float32(golden), Tau, light*2, avogadro*planck, light/1e6)
	x, y := 7, -3
	fmt.Println(x/y, x%y, -x/2, -x>>1, x&^5, x^y, x<<3|1, ^x, float64(x)/float64(y), y%5)
	fmt.Println(math.Inf(1), -math.Inf(1), math.NaN() == math.NaN(), math.MaxInt64, uint64(math.MaxUint64), math.SmallestNonzeroFloat64, math.MaxFloat32)
	fmt.Println(0.1+0.2, float32(0.1)+float32(0.2), 1e100, 1e20, 1e21, 123456789.0, 1.0, float32(16777216.0)+1, 100000000.0, 1e-5, 0.0001)
	f := 0.1
	z := 0.0
	fmt.Println(f*3, f+0.2 == 0.3, 1/z, -1/z, z/z, -z, 1/(-z), int(f*30), math.Mod(-7, 3), math.Remainder(7, 4), math.Cbrt(27))
	fmt.Println(int(3.99+f), int(-3.99-f), math.Round(-2.5), math.RoundToEven(2.5), math.Ceil(-0.5), int64(math.Float64bits(1.5)), math.Hypot(3, 4))
	func() {
		defer func() { fmt.Println(recover()) }()
		zero := x - 7
		fmt.Println(x / zero)
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		idx := 5
		fmt.Println(ps[:3][idx])
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		var m Matrix
		m.Dims()
	}()
}
