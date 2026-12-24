// Package lib can be instantiated by any other package. Its constraint leaves no place for an array, whose length C# does not write.
package lib

type Number interface{ ~int | ~float64 }

func Make[N Number](n N) any { return &struct{ N, Twice N }{n, n + n} }

func Ask[M Number](a any) (M, bool) {
	p, ok := a.(*struct{ N, Twice M })
	if !ok {
		return 0, false
	}
	return p.Twice, true
}
