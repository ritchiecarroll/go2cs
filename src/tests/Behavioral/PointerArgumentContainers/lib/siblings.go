package lib

import "sort"

type List[T any] []T

func First[S ~[]E, E Named](s S) S { _ = s[0].Name(); return s[:1] }
func Names[S ~[]E, E Named](s S) (r []string) {
	for _, x := range s {
		r = append(r, x.Name())
	}
	return
}
func Keys[M ~map[K]V, K comparable, V Named](m M) (r []string) {
	for _, x := range m {
		r = append(r, x.Name())
	}
	sort.Strings(r)
	return
}
func SortBy[S ~[]E, E Named](s S) S {
	sort.Slice(s, func(i, j int) bool { return s[i].Name() < s[j].Name() })
	return s
}
func Boxed[S ~[]E, E Named](s S) any                   { _ = s[0].Name(); return s }
func Set[S ~[]E, E Named](s S, x E)                    { s[0] = x; _ = x.Name() }
func Call[F ~func(E) string, E Named](f F, x E) string { return f(x) + x.Name() }
func Two[S ~[]E, D ~[]S, E Named](d D) string          { return d[0][0].Name() }
func Join[T Named](xs []T) (r string) {
	for _, x := range xs {
		r += x.Name()
	}
	return
}

type Lesser[T any] interface{ Less(T) bool }

func Min[S ~[]E, E interface{ Less(E) bool }](s S) E {
	m := s[0]
	for _, x := range s[1:] {
		if x.Less(m) {
			m = x
		}
	}
	return m
}
func Sort[S ~[]E, E Lesser[E]](s S) S {
	for i := range s {
		for j := i; j > 0 && s[j].Less(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
	return s
}

type SliceOf[E any] interface{ ~[]E }

func Kept[S SliceOf[E], E Named](s S) S { _ = s[0].Name(); return s }
