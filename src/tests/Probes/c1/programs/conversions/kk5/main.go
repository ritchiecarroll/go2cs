package main

import (
	"fmt"
	"time"
)

type N int64

func (n N) Half() N { return n / 2 }

type U uint8

type S string

func (s S) Up() S { return s + "!" }

func gen[T ~int64 | ~float64](a, b T) (T, T, T) { return T(a+b) * 2, a - T(a-b), -T(a-b) / T(b*2) }

func pass(n N) N { return n }

func ret(n, o N) N { return N(n + o) }

func main() {
	n, o := N(300), N(7)
	s, t := S("ab"), S("cd")
	u8 := U(200)
	arr := []int{0, 1, 2, 3, 4}
	d := 90 * time.Second
	fmt.Println("1", N(n+o)*2, 2*N(n+o), n-N(n-o), N(n+o)/o, n/N(o+2), n-N(o)-1)
	fmt.Println("2", time.Duration(d+time.Second)*2, float64(time.Duration(d/7)), int64(time.Duration(d/7)))
	fmt.Println("3", N(n+o).Half(), time.Duration(d/7).Seconds(), -N(n-o), ^N(n|o), N(n+o)<<1, N(n|1)&N(o|8))
	fmt.Println("4", N(n+o) == n+o, N(n+o) > N(n-o), pass(N(n+o)), ret(n, o))
	x := N(n + o)
	x *= N(o + 1)
	x = N(x - o)
	fmt.Println("5", x, []N{N(n + o)}, [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8}[N(o+1)], int(N(n%o)))
	fmt.Println("7", N(n|o).Half(), N(-n).Half(), -N(-n), N(-n)-N(-o), N(^n).Half(), N(n/o).Half(), N(n>>1).Half()*2)
	fmt.Println(gen(n, o))
	fmt.Println(gen(2.5, 0.5))
	fmt.Println("8", S(s+t).Up(), S(s+t) == s+t, S(s + t)[1:3], len(S(s+t)))
	const c = 5
	fmt.Println("9", N(n+c)*2, N(c+n)*c, N(c*2)*n, u8*U(u8+100), U(u8*2)/3, U(u8<<1)>>1, int(U(u8+100))*2)
	var y N = N(n + o)
	m := map[N]N{N(n + 1): N(o + 1)}
	m[N(o+2)] += N(n - 1)
	switch N(n + 1) {
	case N(o + 294):
		fmt.Println("10 switch", y, m, m[N(n+1)])
	}
	if N(n+1) > 5 && !(N(n-o) < N(o-n)) {
		p := &n
		fmt.Println("11", N(*p+1)*2, N(*p*2).Half(), arr[N(o-5)], arr[1:N(o-4)])
	}
	fmt.Println("6", int(N(n<<1)), N(N(n+o)*2)*2, uint8(N(-n)), float32(N(+o)))
}
