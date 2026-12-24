// A conversion to a type its operand already has does nothing in Go but group: `time.Duration(d + s) * 2` is
// `(d + s) * 2`. The converter does not write such a conversion out for a named number type, and dropped the
// grouping with it, so the product took `s` alone.
package main

import (
	"fmt"
	"time"
)

type N int64

func (n N) Half() N { return n / 2 }

type U uint8

type F float64

type S string

func (s S) Up() S { return s + "!" }

func pass(n N) N { return n }

func ret(n, o N) N { return N(n + o) }

func gen[T ~int64 | ~float64](a, b T) (T, T, T) { return T(a+b) * 2, a - T(a-b), -T(a-b) / T(b*2) }

func under(n, o N) {
	fmt.Println("operators:", N(n+o)*2, 2*N(n+o), n-N(n-o), N(n+o)/o, n/N(o+2), n-N(o)-1)
	fmt.Println("shifts and bits:", N(n+o)<<1, N(n|1)&N(o|8), ^N(n|o), n&^N(o-1), N(n>>1)*2)
	fmt.Println("signs:", -N(n-o), -N(-n), N(-n)-N(-o), N(+o)*2)
	fmt.Println("comparisons:", N(n+o) == n+o, N(n+o) > N(n-o))
	fmt.Println("methods:", N(n+o).Half(), N(-n).Half(), N(^n).Half(), N(n|o).Half(), N(n/o).Half())
	fmt.Println("in a conversion:", int(N(n%o)), float64(N(n/o)), uint8(N(n+o)), F(N(n-o)), int(N(n<<1)), uint8(N(-n)))
	fmt.Println("twice:", N(N(n+o)*2)*2, N(N(n+o))*2, N((n+o))*2)
}

func constants(n, o N) {
	const c = 5
	fmt.Println("a constant operand:", N(n+c)*2, N(c+n)*c, N(c*2)*n)
}

func small(u U) {
	fmt.Println("a small type:", u*U(u+100), U(u*2)/3, U(u<<1)>>1, int(U(u+100))*2)
}

func durations(d time.Duration) {
	fmt.Println("durations:", time.Duration(d+time.Second)*2, float64(time.Duration(d/7)), int64(time.Duration(d/7)))
	fmt.Println("their methods:", time.Duration(d/7).Seconds(), time.Duration(d+time.Second).String())
}

func whole(n, o N) {
	x := N(n + o)
	x *= N(o + 1)
	x = N(x - o)
	var y N = N(n + o)
	arr := []int{0, 1, 2, 3, 4}
	m := map[N]N{N(n + 1): N(o + 1)}
	m[N(o+2)] += N(n - 1)
	fmt.Println("whole:", x, y, []N{N(n + o)}, m, arr[N(o-5)], arr[1:N(o-4)], pass(N(n+o)), ret(n, o))

	switch N(n + 1) {
	case N(o + 294):
		fmt.Println("switch:", m[N(n+1)])
	}

	if N(n+1) > 5 && !(N(n-o) < N(o-n)) {
		p := &n
		fmt.Println("through a pointer:", N(*p+1)*2, N(*p*2).Half())
	}
}

func main() {
	under(300, 7)
	constants(300, 7)
	small(200)
	durations(90 * time.Second)
	whole(300, 7)
	fmt.Println(gen[N](300, 7))
	fmt.Println(gen(2.5, 0.5))
	a, b := F(2.75), F(1.5)
	fmt.Println("floats:", F(a*b)-b, a/F(a+b), int(F(a*b))*2)
	s, t := S("ab"), S("cd")
	fmt.Println("strings:", S(s+t).Up(), S(s+t) == s+t, S(s + t)[1:3], len(S(s+t)))
}
