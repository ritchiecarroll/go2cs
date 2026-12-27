package lib

type Namer interface{ Name() string }

func Apply[T Namer](xs []T, f func()) string   { f(); return xs[0].Name() }
func ApplyV[T Namer](f func(), xs ...T) string { f(); return xs[0].Name() }
func Each[T Namer](xs []T, f func(Namer)) (r string) {
	for _, x := range xs {
		f(x)
	}
	for _, x := range xs {
		r += x.Name()
	}
	return
}
func Len[T Namer](xs []T) int {
	n := 0
	for _, x := range xs {
		n += len(x.Name())
	}
	return n
}
func Rev[T Namer](xs ...T) {
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
	_ = xs[0].Name()
}
