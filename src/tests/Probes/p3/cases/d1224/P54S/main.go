// Type parameters named like members of C#'s object and like golib's names.
package main

import "fmt"

func e[ToString, Equals, GetHashCode, GetType any](a ToString, b Equals, c GetHashCode, d GetType) string {
	return fmt.Sprint(a, b, c, d)
}

type h[Equals comparable, ToString any] struct {
	k Equals
	v ToString
}

func (x h[Equals, ToString]) String() string                { return fmt.Sprint(x.k, "=", x.v) }
func (x h[Equals, ToString]) eq(o h[Equals, ToString]) bool { return x.k == o.k }

func g[builtin, sstring any](a builtin, b sstring) (sstring, builtin, string) {
	return b, a, string([]byte("s"))
}

type m[MemberwiseClone any, Finalize any] map[string]MemberwiseClone

func (x m[MemberwiseClone, Finalize]) at(k string, f Finalize) (MemberwiseClone, Finalize) {
	return x[k], f
}

func main() {
	fmt.Println(e(1, "b", 2.5, 'c'))
	x, y := h[int, string]{1, "a"}, h[int, string]{1, "b"}
	fmt.Println(x, y, x.eq(y), x == y)
	fmt.Println(g(1, "s"))
	fmt.Println(m[int, bool]{"k": 4}.at("k", true))
	fmt.Printf("%T %v\n", x, x)
}
