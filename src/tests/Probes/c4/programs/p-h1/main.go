package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

type Animal interface{ Sound() string }
type Dog struct{ Name string }
type Cat struct{ Name string }

func (d Dog) Sound() string  { return d.Name + " woof" }
func (c *Cat) Sound() string { return c.Name + " meow" }

type Account struct {
	Balance float64
	History []string
}

var ErrFunds = errors.New("insufficient funds")

type LimitError struct{ Need, Have float64 }

func (e LimitError) Error() string { return fmt.Sprintf("need %.2f have %.2f", e.Need, e.Have) }

func (a *Account) Withdraw(x float64) error {
	switch {
	case x <= 0:
		return fmt.Errorf("invalid amount %g", x)
	case x > 1000:
		return LimitError{x, a.Balance}
	case x > a.Balance:
		return fmt.Errorf("withdraw %v: %w", x, ErrFunds)
	}
	a.Balance -= x
	a.History = append(a.History, fmt.Sprint("w", x))
	return nil
}

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Saturday Weekday = 6
)

func (d Weekday) String() string {
	switch d {
	case Sunday:
		return "Sun"
	case Monday:
		return "Mon"
	}
	return fmt.Sprintf("Day(%d)", int(d))
}

type List struct {
	head *node
	n    int
}
type node struct {
	v    any
	next *node
}

func (l *List) Push(v any) { l.head = &node{v, l.head}; l.n++ }
func (l *List) Each(f func(int, any) bool) {
	i := 0
	for n := l.head; n != nil; n, i = n.next, i+1 {
		if !f(i, n.v) {
			break
		}
	}
}

func divmod(a, b int) (q, r int, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("recovered: %v", e)
		}
	}()
	q = a / b
	r = a % b
	return
}
func describe(i interface{}) string {
	switch v := i.(type) {
	case nil:
		return "nil"
	case int, int64:
		return fmt.Sprintf("integer %v", v)
	case float64:
		return fmt.Sprintf("float %.1f", v)
	case string:
		return "string " + v
	case []int:
		return fmt.Sprintf("slice len %d", len(v))
	case map[string]int:
		return fmt.Sprintf("map %d", v["a"])
	case error:
		return "error " + v.Error()
	case func() string:
		return "func " + v()
	case Animal:
		return "animal " + v.Sound()
	case *int:
		return fmt.Sprint("ptr ", *v)
	case bool, rune:
		return fmt.Sprintf("%T", v)
	default:
		return fmt.Sprintf("other %T", v)
	}
}
func primes(n int) (ps []int) {
	sieve := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		if sieve[i] {
			continue
		}
		ps = append(ps, i)
		for j := i * i; j <= n; j += i {
			sieve[j] = true
		}
	}
	return
}
func perms(s []int) (out [][]int) {
	var rec func(int)
	rec = func(k int) {
		if k == len(s) {
			out = append(out, slices.Clone(s))
			return
		}
		for i := k; i < len(s); i++ {
			s[k], s[i] = s[i], s[k]
			rec(k + 1)
			s[k], s[i] = s[i], s[k]
		}
	}
	rec(0)
	return
}
func bin(a []int, x int) int {
	lo, hi := 0, len(a)-1
	for lo <= hi {
		if m := lo + (hi-lo)/2; a[m] == x {
			return m
		} else if a[m] < x {
			lo = m + 1
		} else {
			hi = m - 1
		}
	}
	return -(lo + 1)
}
func rev(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	for _, a := range []Animal{Dog{"rex"}, &Cat{"tom"}, &Dog{"ptr"}} {
		fmt.Println(a.Sound())
		if d, ok := a.(Dog); ok {
			fmt.Println("dog", d.Name)
		}
	}
	acc := &Account{Balance: 100}
	for _, x := range []float64{30, -1, 80, 5000, 70} {
		err := acc.Withdraw(x)
		var le LimitError
		switch {
		case err == nil:
			fmt.Println("ok", acc.Balance)
		case errors.Is(err, ErrFunds):
			fmt.Println("funds:", err)
		case errors.As(err, &le):
			fmt.Println("limit:", le.Need, le)
		default:
			fmt.Println("err:", err)
		}
	}
	fmt.Println(acc.History, *acc)
	fmt.Println(Sunday, Saturday, []Weekday{0, 1, 2}, map[Weekday]int{Monday: 1})
	fmt.Printf("%v %d %s %q %x %+v %#v %T\n", Monday, Monday, Monday, Monday, Monday, Monday, Monday, Monday)
	l := &List{}
	for _, v := range []any{1, "two", 3.0, nil, 'x'} {
		l.Push(v)
	}
	l.Each(func(i int, v any) bool { fmt.Print(i, "=", v, " "); return i < 3 })
	fmt.Println(l.n)
	fmt.Println(divmod(7, 2))
	fmt.Println(divmod(-7, 2))
	fmt.Println(divmod(7, 0))
	n := 5
	for _, v := range []any{nil, 1, int64(2), 2.5, "s", []int{1}, map[string]int{"a": 7}, ErrFunds, func() string { return "f" }, Dog{"d"}, &n, true, 'r', uint8(1), []string{}, struct{ X int }{1}, [2]int{}, Dog.Sound, make(chan int), &Cat{}} {
		fmt.Print(describe(v), "; ")
	}
	fmt.Println()
	fmt.Println(primes(30), perms([]int{1, 2, 3}), bin([]int{1, 3, 5, 7}, 5), bin([]int{1, 3}, 4), rev("héllo, 世界"))
	var s []int
	for i := range 6 {
		s = append(s, i)
		fmt.Print(len(s), "/", cap(s), " ")
	}
	a := s[1:3]
	a = append(a, 99)
	b := append(s[:1:1], 77)
	fmt.Println(s, a, b, len(a), cap(a))
	c := make([]int, 2, 10)
	d := append(c, 1)
	e := append(c, 2)
	fmt.Println(d, e, copy(c, []int{9, 9, 9}), c)
	m := map[string][]int{}
	m["a"] = append(m["a"], 1, 2)
	if v, ok := m["b"]; !ok {
		fmt.Println(v == nil, len(v), m)
	}
	delete(m, "zz")
	keys := slices.Collect(maps.Keys(map[string]int{"x": 1, "b": 2}))
	slices.Sort(keys)
	fmt.Println(keys, strings.Join(keys, ","))
	func() {
		for i := 0; i < 3; i++ {
			defer fmt.Print("defer", i, " ")
		}
	}()
	fmt.Println()
	type point struct{ x, y int }
	p := point{1, 2}
	q := &p
	q.x = 9
	pp := *q
	pp.y = 100
	fmt.Printf("%v %+v %#v %T %v\n", p, p, p, p, pp)
	fmt.Printf("|%6d|%-6d|%06d|%6.2f|%-8s|%8s|%t|%c|%U|%e|%08b|%o|%x|%X|%p|\n", 42, 42, 42, 3.14159, "go", "go", true, 'G', 'G', 1234.5, 5, 8, 255, "hi", nil)
	fmt.Println(3/2, 3.0/2, 3%2, -3/2, 1<<3, 7&3, 7|8, 7^2, 7&^2, float64(3)/2, 10/3*3, !true, "a" < "b", 'a', "a"+"b", len("世"), 0.1+0.2, 1e6, 1e21, float32(0.1))
	t := time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC)
	fmt.Println(t, t.Add(48*time.Hour).Format("2006-01-02 Mon"), t.Weekday(), t.Unix(), 90*time.Second, t.Before(t.AddDate(0, 0, 1)))
	var np *Account
	defer func() {
		r := recover()
		fmt.Println("main recovered:", r)
		var arr []int
		defer fmt.Println("last")
		fmt.Fprintln(os.Stderr, "about to fail")
		_ = arr[n]
	}()
	fmt.Println(np.Balance)
}
