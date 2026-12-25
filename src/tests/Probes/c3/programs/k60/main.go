package main

import "fmt"

type T struct{ n int }
type E struct{ s string }

func (e *E) Error() string { return "E:" + e.s }

type buf []byte

func (t *T) put(f float64, u uint8, a any) string { return fmt.Sprintf("%v %v %T", f, u, a) }
func (t *T) wrap(e error, x any) string           { return fmt.Sprintf("%v %T", e == nil, x) }
func (t T) val(arr [2]int, m map[string]int) int  { arr[0] = 9; return arr[0] + len(m) + t.n }
func (t *T) ptr(q *T, s []int, e error) string    { return fmt.Sprint(q == nil, s == nil, e) }
func (t *T) opt(e error, xs ...any) string        { return fmt.Sprint(e, len(xs), xs) }
func (t *T) bytes(b buf, s string) int            { return len(b) + len(s) }
func (t *T) fn(f func(int) int, n int) int        { return f(n) }

type I interface {
	put(float64, uint8, any) string
}

func main() {
	t := &T{1}
	arr := [2]int{1, 2}
	fmt.Println((*T).put(t, 1, 2, 3), (*T).put(nil, 1/4.0, 'a', nil))
	fmt.Println((*T).wrap(t, &E{"x"}, uint8(1)), (*T).wrap(t, nil, nil))
	fmt.Println(T.val(*t, arr, nil), arr)
	fmt.Println((*T).ptr(t, nil, nil, &E{"y"}), (*T).ptr(nil, t, []int{}, nil))
	fmt.Println((*T).opt(t, nil), (*T).opt(t, nil, nil), (*T).opt(t, &E{"z"}, nil, 1), (*T).opt(nil, nil, []any{1, 2}))
	fmt.Println((*T).opt(t, nil, []any{1, 2}...))
	fmt.Println((*T).bytes(t, []byte("ab"), "c"), (*T).fn(t, func(i int) int { return i * 2 }, 4))
	fmt.Println(I.put(t, 1, 2, "s"), I.put(t, 1, 2, nil))
}
