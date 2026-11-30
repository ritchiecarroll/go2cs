package main

import "fmt"

// A spread of untyped nil, f(nil...), hands the variadic parameter a nil slice, exactly as f() does.

func sum(nums ...int) int {
	fmt.Println("  sum: nil", nums == nil, "len", len(nums))
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func join(sep string, parts ...string) string {
	fmt.Println("  join: nil", parts == nil, "len", len(parts))
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}

type logger struct{ lines int }

func (l *logger) logf(format string, args ...any) {
	l.lines++
	fmt.Println("  logf:", format, "nil", args == nil, "len", len(args))
}

func count[T any](xs ...T) int {
	fmt.Println("  count: nil", xs == nil, "len", len(xs))
	return len(xs)
}

func lists(xs ...[]int) int {
	fmt.Println("  lists: nil", xs == nil, "len", len(xs))
	return len(xs)
}

func main() {
	fmt.Println("sum(nil...) =", sum(nil...))
	fmt.Println("sum() =", sum())
	fmt.Println("sum([]int(nil)...) =", sum([]int(nil)...))
	fmt.Println("sum(1, 2, 3) =", sum(1, 2, 3))
	fmt.Printf("join(\"-\", nil...) = %q\n", join("-", nil...))

	var l logger
	l.logf("method", nil...)
	fmt.Println("lines =", l.lines)

	f := sum
	fmt.Println("f(nil...) =", f(nil...))

	fmt.Println("count[int](nil...) =", count[int](nil...))
	fmt.Printf("fmt.Sprint(nil...) = %q\n", fmt.Sprint(nil...))
	fmt.Println("append([]int{1}, nil...) =", append([]int{1}, nil...))
	fmt.Println("lists(nil...) =", lists(nil...))
	// (`defer sum(nil...)` is deliberately absent. Any spread into a deferred or spawned call, nil or
	// not, hands golib's defer<T> a ref-struct pack as its type argument, which C# refuses (CS9244).
	// That wall is on the board and predates this row; the nil operand there is typed correctly.)
}
