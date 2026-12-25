// Conversions that change nothing: the operand has the type already. Each keeps its grouping.
package main

import "fmt"

type Dur int64
type N int
type F float64
type U8 uint8
type B bool
type St string

func (d Dur) String() string { return fmt.Sprint(int64(d), "d") }
func (d Dur) Half() Dur      { return d / 2 }
func (n N) Double() N        { return n * 2 }
func (f F) Neg() F           { return -f }
func (b B) Not() B           { return !b }
func (s St) Len() int        { return len(s) }

const cd Dur = 7

type rec struct{ d, s Dur }

var calls int

func get() Dur { calls++; return 5 }

func take(d Dur) Dur              { return d + 1 }
func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func dbl[T ~int64](a, b T) T               { return T(a+b) * 2 }
func sub[T ~int64 | ~float64](a, b, c T) T { return a - T(b-c) }

func u0001() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(Dur(d+s)*2, Dur(d-s)/2, 2*Dur(d+s), Dur(d+s)%7, Dur(d|s)&3, Dur(d+s)<<1, Dur(d+s)>>1, Dur(d^s)*2)
}

func u0002() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(-Dur(d+s), ^Dur(d|s), Dur(-d)*2, Dur(^d)+1, -Dur(-d), Dur(+d)-s, -Dur(d-s)*2, ^Dur(d+s)*2)
}

func u0003() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(Dur(-d).String(), Dur(d+s).String(), Dur(d*2).Half(), Dur(-d).Half(), Dur(d-s).Half().String(), Dur(^d).Half(), Dur(d).Half())
}

func u0004() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(Dur(d+s) == s*2, Dur(d-s) < 0, !(Dur(d+s) > s), Dur(d-s) != Dur(s-d), Dur(d&s) == 2, 1 == Dur(d&s)>>1)
}

func u0005() string {
	a, b, c := F(8), F(2), F(4)
	return fmt.Sprint(F(a+b)*c, F(a/b)/c, a/F(b*c), a-F(b-c), a/F(b/c), F(a-b).Neg(), F(-a).Neg(), -F(a-b)*c, a*F(b+c), F(a+b)*F(b+c))
}

func u0006() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(d-Dur(s-d), d%Dur(s%5+2), d<<Dur(1+1), d/Dur(s-1), d-Dur(s+d)-Dur(s-d), s*Dur(d-s)*s, d&^Dur(s|1), d>>Dur(s-2))
}

func u0007() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(Dur(Dur(d+s)*2)*3, Dur((d+s))*2, Dur(Dur(d)+Dur(s))*2, Dur(Dur(Dur(d-s)))*2, Dur(Dur(d+s)-Dur(s-d))*2, Dur(Dur(-d))*2)
}

func u0008() string {
	d, s := Dur(10), Dur(3)
	x := Dur(d + s)
	y := Dur(-d)
	var z Dur = Dur(d - s)
	arr := []Dur{Dur(d + s), Dur(d+s) * 2, Dur(-d), -Dur(d - s)}
	m := map[Dur]Dur{Dur(d + s): Dur(d-s) * 2}
	c := make(chan Dur, 2)
	c <- Dur(d + s)
	c <- Dur(d+s) * 2
	f := func() Dur { return Dur(d + s) }
	g := func() Dur { return Dur(d+s) * 2 }
	return fmt.Sprint(x, y, z, arr, m, <-c, <-c, f(), g(), take(Dur(d+s)), take(Dur(d+s)*2), take(Dur(-d)))
}

func u0009() string {
	i := N(1)
	arr := []int{10, 20, 30, 40, 50, 60}
	return fmt.Sprint(arr[N(i+1)], arr[N(i+1)*2], arr[N(i+1):N(i+2)*2], N(i+1).Double(), N(-i).Double(), N(i-3).Double(), len(arr[:N(i+1)*2]), arr[N(i+1)-N(i-1)])
}

func u0010() string {
	s := Dur(3)
	calls = 0
	r := fmt.Sprint(Dur(-get())*2, Dur(-get()+s)*2, -Dur(get()-s), Dur(get())*2, Dur(get()+get())*2, s-Dur(get()-get()-s))
	return fmt.Sprint(r, " calls=", calls)
}

func u0011() string {
	d := Dur(10)
	return fmt.Sprint(Dur(cd+1)*2, Dur(cd*2)/4, Dur(cd+d)*2, Dur(d-cd)*cd, cd-Dur(cd-d), Dur(cd-1)%4, Dur(-cd)*2, Dur(cd<<1)+1)
}

func u0012() string {
	d, s, n := Dur(10), Dur(3), 2
	return fmt.Sprint(Dur(d/s)*2, Dur(d<<n)*2, Dur(d%s)*3, Dur(d&^s)*2, 2-Dur(d/s), s-Dur(d<<n), s/Dur(d/3), Dur(d>>n)-s, d/Dur(d/s), d%Dur(d%7), d*Dur(d/s)/s)
}

func u0013() string {
	d, s := Dur(10), Dur(3)
	x := Dur(100)
	x *= Dur(d + s)
	x -= Dur(d - s)
	x /= Dur(d-s) - 2
	y := Dur(100)
	y -= Dur(d-s) * 2
	y <<= N(1 + 1)
	y %= Dur(d + s)
	x++
	return fmt.Sprint(x, y)
}

func u0014() string {
	return fmt.Sprint(dbl(Dur(3), Dur(4)), dbl[int64](3, 4), sub(Dur(10), Dur(3), Dur(1)), sub(F(10), F(3), F(1)), sub[int64](10, 3, 1))
}

func u0015() string {
	d, s := Dur(10), Dur(3)
	p := &d
	st := rec{d, s}
	ds := []Dur{d, s}
	ps := &st
	return fmt.Sprint(Dur(*p+s)*2, Dur(st.d+st.s)*2, Dur(ds[0]+ds[1])*2, Dur(ps.d-ps.s)*2, s-Dur(*p-s), Dur(-*p)*2, Dur(-st.d).Half(), Dur(-ds[1])*2)
}

func u0016() string {
	a, b, c := B(true), B(true), B(false)
	return fmt.Sprint(B(a || b) && c, c && B(a || b), B(!a) || b, B(!c).Not(), B(a && c).Not(), !B(a || c), B(a == c) == c, B(a != c) != c)
}

func u0017() string {
	a, b := St("ab"), St("cde")
	return fmt.Sprint(St(a + b)[1:], St(a + b)[0], len(St(a+b)), St(a+b).Len(), St(a+b) == "abcde", St(a+b)+b, St(a + b)[1:3]+a)
}

func u0018() string {
	a, b := U8(200), U8(100)
	return fmt.Sprint(U8(a+b)*2, U8(a+b)>>1, U8(a-b)/3, -U8(a+b), U8(a+b)/U8(b-a+101), ^U8(a|b), U8(a*b)+1, 255-U8(a-b))
}

func u0019() string {
	d, s := Dur(10), Dur(3)
	return fmt.Sprint(Dur(d+s)*Dur(d-s), Dur(d+s)-Dur(d-s), Dur(d+s)/Dur(s-d+8), Dur(d+s)%Dur(d-s), Dur(d|s)^Dur(d&s), Dur(d+s)+Dur(d-s)*Dur(s-1))
}

func u0020() string {
	s := Dur(3)
	ch := make(chan Dur, 4)
	ch <- 10
	ch <- 20
	ch <- 30
	ch <- 40
	a := Dur(<-ch+s) * 2
	b := Dur(<-ch) * 2
	c := s - Dur(<-ch-s)
	e := Dur(-<-ch) * 2
	return fmt.Sprint(a, b, c, e)
}

func u0021() string {
	d, s := Dur(10), Dur(3)
	ok := Dur(d+s) > 12 && Dur(d-s) < 8
	r := ""
	if Dur(d+s)*2 == 26 {
		r += "if "
	}
	switch Dur(d+s) * 2 {
	case Dur(cd+6) * 2:
		r += "case "
	}
	for i := Dur(0); i < Dur(d-s)*2; i += Dur(s + s) {
		r += "."
	}
	return fmt.Sprint(ok, r, fmt.Sprintf("%v %d %T", Dur(d+s)*2, Dur(d-s)*2, Dur(d+s)))
}

func u0022() string {
	d, s := Dur(10), Dur(3)
	i := 4
	return fmt.Sprint(Dur(d+s)*Dur(i), int64(Dur(d+s))*2, int(Dur(d-s)*2)+i, float64(Dur(d+s))/2, F(Dur(d+s)*2)/4, Dur(int64(d)+int64(s))*2, Dur(i+1)*2, N(i+1)*2, N(len("abc")+1)*2)
}

func main() {
	for i, f := range []func() string{u0001, u0002, u0003, u0004, u0005, u0006, u0007, u0008, u0009, u0010, u0011, u0012, u0013, u0014, u0015, u0016, u0017, u0018, u0019, u0020, u0021, u0022} {
		show(i+1, f)
	}
}
