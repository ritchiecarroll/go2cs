// Type parameters named int, len and cap.
package main

import "fmt"

func tp2[int any](v int) int { return v }

func tp3[len, cap any](a len, b cap) string { return fmt.Sprint(a, b) }

type Box[error any] struct{ v error }

func (b Box[error]) get() error { return b.v }

func main() {
	fmt.Println(tp2("v"), tp2(2.5), tp3(1, "z"), Box[string]{"b"}.get(), Box[int]{3})
}
