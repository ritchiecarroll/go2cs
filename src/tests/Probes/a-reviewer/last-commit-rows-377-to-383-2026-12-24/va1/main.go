// append of variadic funcs to a defined list of them: declared funcs, literals, method values, variables, nil, a generic
// instance, a spread, and the same into a plain slice, a field and a map element.
package main

import "fmt"

type Filters []func(msg string, args ...any) bool
type Ops []func(xs ...int) int
type Op func(xs ...int) int
type OpList []Op

type T struct{ k int }

func (t T) add(xs ...int) int   { return t.k + sum(xs...) }
func (t *T) padd(xs ...int) int { t.k++; return t.k + len(xs) }

type Holder struct {
	ops  Ops
	byN  map[string]Ops
	list OpList
}

func sum(xs ...int) (n int) {
	for _, x := range xs {
		n += x
	}
	return
}

func gsum[N int | float64](xs ...N) (n N) {
	for _, x := range xs {
		n += x
	}
	return
}

func yes(msg string, args ...any) bool { return msg != "" }

func pick(neg bool) func(xs ...int) int {
	if neg {
		return func(xs ...int) int { return -sum(xs...) }
	}
	return nil
}

func run(ops []func(xs ...int) int) (out []string) {
	for _, op := range ops {
		if op == nil {
			out = append(out, "nil")
			continue
		}
		out = append(out, fmt.Sprint(op(1, 2, 3), "/", op()))
	}
	return
}

func main() {
	var fs Filters
	fs = append(fs, yes, func(msg string, args ...any) bool { return len(args) > 1 })
	fs = append(fs, fs[0])
	fmt.Println("01", len(fs), fs[0]("m"), fs[0](""), fs[1]("m", 1), fs[1]("m", 1, "two"), fs[2]("x", nil))
	var ops Ops
	t := T{10}
	v := sum
	var nilF func(...int) int
	ops = append(ops, sum, t.add, t.padd)
	ops = append(ops, v, nilF, gsum[int], pick(true), pick(false), nil)
	ops = append(ops, func(xs ...int) int { return len(xs) * 100 })
	fmt.Println("02", len(ops), run(ops), t.k)
	ops = append(ops[:2], Ops{sum, func(xs ...int) int { return -1 }}...)
	ops = append(Ops{func(xs ...int) int { return 7 }}, ops...)
	fmt.Println("03", len(ops), run(ops))
	var plain []func(xs ...int) int
	plain = append(plain, sum, func(xs ...int) int { return 2 }, t.add, nil)
	h := &Holder{byN: map[string]Ops{}}
	h.ops = append(h.ops, sum, func(xs ...int) int { return 3 })
	h.byN["a"] = append(h.byN["a"], t.add, func(xs ...int) int { return 4 })
	h.list = append(h.list, sum, Op(t.add), func(xs ...int) int { return 5 }, nil)
	fmt.Println("04", run(plain), run(h.ops), run(h.byN["a"]), len(h.list), h.list[0](1), h.list[1](), h.list[2](9), h.list[3] == nil)
	grow := func(o Ops, f func(xs ...int) int) Ops { return append(o, f, sum) }
	fmt.Println("05", run(grow(nil, func(xs ...int) int { return 6 })), run(grow(Ops{nil}, nil)), run(append(Ops(nil), ops[0])))
}
