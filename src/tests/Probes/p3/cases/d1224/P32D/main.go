package main

import (
	"fmt"
	"strings"
)

type namer interface{ Name() string }
type sizer interface {
	Name() string
	Size() int
}

type plain struct{ name string }

func (p *plain) Name() string {
	if p == nil {
		return "nil-plain"
	}
	return p.name
}
func (p *plain) Size() int { return len(p.name) }

type other struct{ n int }

func (o *other) Name() string { return fmt.Sprint("other", o.n) }

type val struct{ s string }

func (v val) Name() string { return "val:" + v.s }

type box[E any] struct{ e E }

func (b *box[E]) Name() string { return fmt.Sprint("box:", b.e) }

func try(f func() string) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic: " + strings.TrimPrefix(fmt.Sprint(r), "interface conversion: ")
		}
	}()
	return f()
}

// two-value and one-value forms
func pick[T namer](v T, x any) string {
	if y, ok := x.(T); ok {
		return "hit " + y.Name() + "/" + v.Name()
	}
	return "miss " + v.Name()
}

func must[T namer](v T, x any) string {
	return try(func() string { return x.(T).Name() + "/" + v.Name() })
}

// from an interface with methods
func from[T namer](v T, x namer) string {
	y, ok := x.(T)
	if !ok {
		return try(func() string { return x.(T).Name() }) + "/" + v.Name()
	}
	return "hit " + y.Name()
}

// the switch
func which[T namer](v T, xs ...any) string {
	out := v.Name() + ":"
	for _, x := range xs {
		switch y := x.(type) {
		case nil:
			out += " nil"
		case T:
			out += " T=" + y.Name()
		case *other, val:
			out += " ov"
		case namer:
			out += " namer=" + y.Name()
		default:
			out += fmt.Sprintf(" %T", y)
		}
	}
	return out
}

// what comes back is the pointer itself
func same[T sizer](v T, x any) string {
	y, ok := x.(T)
	if !ok {
		return "miss"
	}
	list := []T{v, y}
	m := map[any]int{}
	m[any(v)]++
	m[any(y)]++
	return fmt.Sprint(any(y) == any(v), any(y) == x, len(m), list[1].Size(), size(y), y.Name())
}

func size[T sizer](v T) int { return v.Size() + len(v.Name()) }

// made inside, asked inside and outside
func made[T namer](v T) (any, bool) {
	a := any(v)
	_, ok := a.(T)
	return a, ok
}

type keeper[T namer] struct{ kept []T }

func (k *keeper[T]) add(xs ...any) int {
	for _, x := range xs {
		if y, ok := x.(T); ok {
			k.kept = append(k.kept, y)
		}
	}
	n := 0
	for _, each := range k.kept {
		n += len(each.Name())
	}
	return n
}

func two[A namer, B namer](a A, b B, x any) string {
	_, isA := x.(A)
	_, isB := x.(B)
	return fmt.Sprint(isA, isB, a.Name(), b.Name())
}

func main() {
	a, b := &plain{"a"}, &plain{"bb"}
	o := &other{1}
	var nilp *plain
	var asNamer namer = b
	fmt.Println("1", pick(a, any(b)), "|", pick(a, any(a)), "|", pick(a, any(o)), "|", pick(a, nil), "|", pick(a, any(nilp)), "|", pick(a, any(asNamer)), "|", pick(a, any(*b)), "|", pick(a, any("s")))
	fmt.Println("2", must(a, any(b)), "|", must(a, any(o)), "|", must(a, nil), "|", must(a, any(nilp)), "|", must(a, 7))
	fmt.Println("3", from(a, b), "|", from(a, o), "|", from(a, nil), "|", from(a, val{"v"}), "|", from(a, nilp))
	fmt.Println("4", which(a, b, o, nil, val{"v"}, nilp, 1, asNamer, &box[int]{1}))
	fmt.Println("5", same(a, any(a)), "|", same(a, any(b)), "|", same(b, any(asNamer)), "|", same(a, any(o)))

	// a value type argument and an interface argument take the old path
	fmt.Println("6", pick(val{"x"}, any(val{"y"})), "|", pick(val{"x"}, any(&val{"y"})), "|", pick(val{"x"}, any(b)), "|", pick[namer](a, any(o)), "|", pick[namer](a, any(1)), "|", must(val{"x"}, any(b)), "|", which(val{"x"}, val{"y"}, b))

	// a generic element
	bx := &box[int]{7}
	fmt.Println("7", pick(bx, any(&box[int]{8})), "|", pick(bx, any(&box[string]{"s"})), "|", must(bx, any(b)), "|", which(bx, bx, &box[string]{"t"}, b))

	made1, ok1 := made(a)
	p1, ok2 := made1.(*plain)
	_, ok3 := made1.(namer)
	fmt.Println("8", ok1, ok2, ok3, p1 == a, pick(b, made1), must(o, made1))

	k := &keeper[*plain]{}
	fmt.Println("9", k.add(a, o, b, nil, nilp, asNamer, "s"), len(k.kept), k.kept[0] == a, k.kept[3] == b, two(a, o, any(o)), two(a, b, any(b)), two(o, a, any(nilp)))
}
