package main

import "fmt"

func Gen[T any](vals ...T) <-chan T {
	ch := make(chan T, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func MapC[T, U any](in <-chan T, f func(T) U) []U {
	var out []U
	for v := range in {
		out = append(out, f(v))
	}
	return out
}

func Compose[A, B, C any](f func(A) B, g func(B) C) func(A) C {
	return func(a A) C { return g(f(a)) }
}

func main() {
	out := MapC(Gen(1, 2, 3), func(i int) string { return fmt.Sprint(i * i) })
	fmt.Println(out)
	h := Compose(func(s string) int { return len(s) }, func(n int) bool { return n%2 == 0 })
	fmt.Println(h("ab"), h("abc"))
	var fs []func(int) int
	for i := 0; i < 3; i++ {
		fs = append(fs, func(x int) int { return x + i })
	}
	fmt.Println(MapC(Gen(fs...), func(f func(int) int) int { return f(10) }))
}
