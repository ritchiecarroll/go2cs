package main

import (
	"fmt"
	"time"
)

type N int
type U8 uint8
type F float64
type Str string
type B bool
type P *int
type L []int
type Al = time.Duration
type Kind uint8

func (n N) Twice() N       { return n * 2 }
func (n *N) Inc()          { *n++ }
func (s Str) Len() int     { return len(s) }
func (n N) String() string { return fmt.Sprintf("N%d", int(n)) }

func f(n N) N          { return n }
func g(n ...N) int     { return len(n) }
func r(a, b N) N       { return N(a + b) }
func r2(a, b N) (N, N) { return N(a - b), N(a+b) / N(b-1) }

func main() {
	d := 91 * time.Second
	fmt.Println(time.Duration(d+time.Second)*2, time.Duration(d-time.Second)/2, float64(time.Duration(d/7)), Al(d+1)*3, time.Duration(d+time.Second).Seconds())
	var n, o N = 300, 7
	fmt.Println(int(N(n+o)/o), int(n-N(n-o)), int(N(n+o)%10), int(-N(n-o)), int(^N(n|o)), int(N(n+o)<<2), int(1<<N(o-4)), int(N(n^o)&0xf), int(N(-n)-o), int(o*N(n-o)), int(N(N(n+o))*2))
	fmt.Println(N(n+o).Twice(), N(n-o), f(N(n+o))*2, g(N(n+o), N(n-o)), r(n, o), N(n+o) == 307, N(n+o) > N(n-o), N(n-o)+N(n+o)*N(o-6))
	a, b := r2(n, o)
	fmt.Println(a, b)
	var u, w U8 = 200, 100
	fmt.Println(U8(u+w)/2, U8(u+w)>>1, int(U8(u+w)), U8(u-w)*U8(w+1), U8(u+w) < 50, U8(u&^w)|1)
	var x, y F = 1.5, 0.25
	fmt.Println(F(x+y)*2, F(x-y)/F(x+y), -F(x+y), float32(F(x*y))+1)
	var s, t Str = "ab", "cde"
	fmt.Println(Str(s + t)[2], len(Str(s+t)), Str(s+t).Len(), Str(s + t)[1:3], Str(s+t)+"!", Str(s+t) == "abcde", string(Str(s+t))+"?")
	var p, q B = true, false
	fmt.Println(!B(p && q), B(p || q) && q, B(p && q) || p, !B(!p))
	l := L{1, 2, 3}
	fmt.Println(L(l[1:])[0], len(L(append(l, 4))), L(l)[2])
	i := 5
	fmt.Println(int(i+3)*2, int(i+3)/int(i-3), -int(i+3), int64(int(i+3))*2, uint32(uint32(i)+3)*2)
	arr := []int{10, 20, 30}
	fmt.Println(arr[N(o-6)], arr[N(N(o-6)+1)], arr[int(i-4)*2])
	m := map[N]string{N(n + o): "sum", N(n+o) * 2: "twice"}
	fmt.Println(m[307], m[614], len(m))
	c := time.Duration(d + time.Second)
	c += time.Duration(d - time.Second)
	c *= time.Duration(2)
	fmt.Println(c, time.Duration(d+time.Second)*time.Duration(o-5))
	switch N(n+o) / 2 {
	case 153:
		fmt.Println("153")
	default:
		fmt.Println("other")
	}
	const k Kind = 3
	kk := Kind(2)
	fmt.Println(Kind(k+1)*2, Kind(kk+1)*kk, Kind(kk|4)&^1)
	if v := N(n-o) - N(o+1); v > 0 {
		fmt.Println(v)
	}
	for j := N(o - 5); j < N(o-1)-1; j++ {
		fmt.Print(j, " ")
	}
	fmt.Println(func() N { return N(n+o) * N(o-5) }())
}
