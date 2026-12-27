package lib

import (
	"fmt"
	"slices"
	"strings"
)

type Keyed interface {
	comparable
	String() string
}

func Has[K Keyed](ks []K, k K) bool { return slices.Contains(ks, k) && k.String() != "" }
func At[K Keyed](ks []K, k K) int   { _ = k.String(); return slices.Index(ks, k) }
func Join[S fmt.Stringer](ss []S) (r string) {
	for _, s := range ss {
		r += s.String() + ";"
	}
	return
}
func Strings[S fmt.Stringer](ss ...S) (r []string) {
	for _, s := range ss {
		r = append(r, s.String())
	}
	return
}
func Upper[S fmt.Stringer](ss []S) []string {
	r := Strings(ss...)
	for i := range r {
		r[i] = strings.ToUpper(r[i])
	}
	return r
}
