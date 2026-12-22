package lib

type Namer interface{ Name() string }

// Walk reaches N only inside []N: an inferred call widens the slice to the constraint.
func Walk[N Namer](ns []N) string {
	s := "walk:"
	for _, n := range ns {
		s += n.Name()
	}
	return s
}

// One reaches T directly: the non-self constraint proxy.
func One[T Namer](x T) string { return "one:" + x.Name() }

func helper() int {
	v := struct{ Q int }{10}
	return v.Q
}

// Shared's result is the struct an unexported function lifted first.
func Shared() struct{ Q int } { return struct{ Q int }{helper() + 1} }

type hidden struct{ H int }

// Mentions' result holds an unexported type.
func Mentions() struct{ In hidden } { return struct{ In hidden }{hidden{12}} }

func Pair() struct{ A int } { return struct{ A int }{1} }

func Rows() []struct{ R int } { return []struct{ R int }{{2}} }

func Ptr() *struct{ P int } { return &struct{ P int }{3} }

func Keyed() map[string]struct{ K int } { return map[string]struct{ K int }{"k": {4}} }

func Both() (struct{ B int }, error) { return struct{ B int }{6}, nil }

type Mover[T any] interface{ Move(T) T }

// WalkAll reaches M only inside []M, and M's constraint names the other type parameter.
func WalkAll[T any, M Mover[T]](ms []M, v T) T {
	for _, m := range ms {
		v = m.Move(v)
	}
	return v
}

// Count reaches T only inside []T, under a constraint written in place.
func Count[T interface{ Len() int }](xs []T) (n int) {
	for _, x := range xs {
		n += x.Len()
	}
	return
}

// Zero returns the zero value of a type parameter it reaches only inside []T.
func Zero[T Namer](xs []T) any { var z T; return z }

// Last stores the zero value, then the elements, in a variable of the constraint.
func Last[T Namer](xs []T) (last Namer) {
	var z T
	last = z
	for _, x := range xs {
		last = x
	}
	return
}

// Boxed puts the elements and the zero values of a longer slice in a []any.
func Boxed[T interface{ Name() string }](xs []T) []any {
	pad := make([]T, len(xs)+1)
	copy(pad, xs)
	out := []any{}
	for _, p := range pad {
		out = append(out, p)
	}
	return out
}
