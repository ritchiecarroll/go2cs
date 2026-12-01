package main

import "fmt"

type A interface{ ~string }
type B interface{ A }
type C interface {
	~string
	comparable
}
type D interface {
	B
	String() string
}
type E interface{ A | ~[]byte }

type Mode string

func (m Mode) String() string { return "mode:" + string(m) }

func eqB[T B](t T) bool { return t == "on" }
func eqC[T C](t T) bool { return t == "on" }
func eqD[T D](t T) bool { return t == "on" }
func lenE[T E](t T) int { return len(t) }

func sw[T A](t T, n int) string {
	switch {
	case t == "a" || t == "b":
		return "ab"
	case "c" == t:
		return "c"
	case t == "d", n == 1:
		return "d1"
	case t > "x":
		return "big"
	}
	return "other"
}

func tagged[T A](t T) string {
	switch t {
	case "a", "b":
		return "ab"
	case T("c"):
		return "c"
	}
	return "other"
}

func conv[T A](t T) string {
	b := make([]byte, 8)
	n := copy(b, t)
	m := copy(b[n:], t)
	r := []rune(t)
	bs := []byte(t)
	return fmt.Sprint(Mode(t).String(), n, m, len(r), len(bs), Mode(t) == "a", string(Mode(t)))
}

func next() string { fmt.Print("n"); return "k" }

func mm[T A](a, b, c T) (T, T, T) {
	return min(a, b, c), max(a, "m", c), min(a, b, c, T(next()))
}

func main() {
	fmt.Println(eqB("on"), eqC(Mode("on")), eqD(Mode("on")), lenE([]byte("ab")), lenE("abc"))
	fmt.Println(sw("a", 0), sw("c", 0), sw("q", 1), sw("z", 0), sw(Mode("b"), 0))
	fmt.Println(tagged("b"), tagged(Mode("c")), tagged("z"))
	fmt.Println(conv("héy"), conv(Mode("a")))
	fmt.Println(mm("b", "a", "c"))
	fmt.Println(mm(Mode("x"), Mode("y"), Mode("z")))
}
