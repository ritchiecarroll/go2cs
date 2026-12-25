package main

import "fmt"

type T struct{ n int }
type E struct{ s string }
type buf []byte

func (e *E) Error() string { return "E:" + e.s }

func (t *T) Sum(a ...int) (s int) {
	for _, v := range a {
		s += v
	}
	return s + len(a)
}

func (t *T) lock(f float64, u uint8, a any) string { return fmt.Sprintf("%v %v %T", f, u, a) }
func (t *T) ptr(q *T, s []int, e error) string     { return fmt.Sprint(q == nil, s == nil, e) }
func (t *T) opt(e error, xs ...any) string         { return fmt.Sprint(e, len(xs), xs) }
func (t *T) bytes(b buf, s string) int             { return len(b) + len(s) }
func (t *T) fn(f func(int) int, n int) int         { return f(n) }

func (t T) join(sep string, a ...string) string         { return fmt.Sprint(t.n, sep, a) }
func (t T) size(m map[string]int) int                   { return len(m) + t.n }
func (t T) find(m map[string]int, k string) (int, bool) { v, ok := m[k]; return v, ok }
func (t T) both(arr [2]int, m map[string][]int) int     { arr[0] = 9; return arr[0] + len(m) + t.n }

type I interface {
	lock(float64, uint8, any) string
}

func main() {
	// The receiver is the first argument, so nil is a *T here and the method's own arguments start at the second.
	fmt.Println((*T).Sum(nil, 1, 2), (*T).Sum(nil), (*T).Sum(&T{1}, 1), (*T).Sum(nil, []int{1, 2}...))

	t := &T{1}
	fmt.Println((*T).lock(t, 1, 2, 3), (*T).lock(nil, 1/4.0, 'a', nil))
	fmt.Println((*T).ptr(t, nil, nil, &E{"y"}), (*T).ptr(nil, t, []int{}, nil))
	fmt.Println((*T).opt(t, nil), (*T).opt(t, nil, nil), (*T).opt(t, &E{"z"}, nil, 1), (*T).opt(nil, nil, []any{1, 2}))
	fmt.Println((*T).opt(t, nil, []any{1, 2}...))
	fmt.Println((*T).bytes(t, []byte("ab"), "c"), (*T).fn(t, func(i int) int { return i * 2 }, 4))
	fmt.Println(T.join(T{1}, "-", "a", "b"), T.join(*t, "+"))
	fmt.Println(I.lock(t, 1, 2, "s"), I.lock(t, 1, 2, nil))

	// A method with a map parameter.
	m := map[string]int{"a": 1}
	arr := [2]int{1, 2}
	fmt.Println(T.size(T{}, m), T.size(*t, nil))
	fmt.Println(T.find(T{}, m, "a"))
	fmt.Println(T.both(*t, arr, nil), arr)
	f := T.both
	var g func(T, map[string]int) int = T.size
	fmt.Println(f(T{}, arr, map[string][]int{"k": nil}), arr, g(T{5}, m))
}
