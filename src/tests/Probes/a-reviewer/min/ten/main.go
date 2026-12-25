// Ten ordinary shapes, to read what the converter writes for them.
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

// 1. a struct with methods
type Account struct {
	Owner   string
	Balance int
	history []string
}

func NewAccount(owner string) *Account { return &Account{Owner: owner} }

func (a *Account) Deposit(n int) {
	a.Balance += n
	a.history = append(a.history, fmt.Sprintf("deposit %d", n))
}

func (a Account) String() string { return fmt.Sprintf("%s: %d", a.Owner, a.Balance) }

// 2. a slice loop
func total(xs []int) int {
	sum := 0
	for i, x := range xs {
		if i%2 == 0 {
			sum += x
		}
	}
	for i := 0; i < len(xs); i++ {
		sum += xs[i]
	}
	return sum
}

// 3. a map read with comma-ok
func lookup(m map[string]int, key string) (int, error) {
	if v, ok := m[key]; ok {
		return v, nil
	}
	return 0, errors.New("no such key: " + key)
}

// 4. a goroutine with a channel
func squares(n int) []int {
	ch := make(chan int)
	var wg sync.WaitGroup
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			ch <- v * v
		}(i)
	}
	go func() {
		wg.Wait()
		close(ch)
	}()
	var out []int
	for v := range ch {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

// 5. defer and recover
func safeDiv(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	q = a / b
	return
}

// 6. a type switch
func describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprint("int ", x+1)
	case string:
		return "string " + strings.ToUpper(x)
	case []int:
		return fmt.Sprint("slice of ", len(x))
	case error:
		return "error " + x.Error()
	default:
		return fmt.Sprintf("other %T", x)
	}
}

// 7. a generic function
type Number interface{ ~int | ~float64 }

func Max[T Number](xs ...T) (m T) {
	for i, x := range xs {
		if i == 0 || x > m {
			m = x
		}
	}
	return
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// 8. an interface with an embed
type Shape interface {
	Area() float64
}

type Named interface {
	Shape
	fmt.Stringer
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64  { return r.W * r.H }
func (r Rect) String() string { return fmt.Sprintf("rect %gx%g", r.W, r.H) }

type Labeled struct {
	Rect
	Label string
}

// 9. a switch
func grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	}
	switch score / 10 {
	case 7:
		return "C"
	case 6, 5:
		return "D"
	default:
		return "F"
	}
}

// 10. a closure
func counter(step int) func() int {
	n := 0
	return func() int {
		n += step
		return n
	}
}

func main() {
	acct := NewAccount("ann")
	acct.Deposit(5)
	acct.Deposit(7)
	fmt.Println(acct, len(acct.history))
	fmt.Println(total([]int{1, 2, 3}))
	m := map[string]int{"a": 1}
	v, err := lookup(m, "a")
	_, err2 := lookup(m, "b")
	fmt.Println(v, err, err2)
	fmt.Println(squares(4))
	fmt.Println(safeDiv(6, 3))
	fmt.Println(safeDiv(1, 0))
	fmt.Println(describe(nil), describe(1), describe("s"), describe([]int{1}), describe(err2), describe(2.5))
	fmt.Println(Max(1, 5, 3), Max(1.5, 0.5), Map([]int{1, 2}, func(i int) string { return fmt.Sprint(i * 2) }))
	var s Named = Labeled{Rect{2, 3}, "box"}
	fmt.Println(s, s.Area())
	fmt.Println(grade(95), grade(85), grade(75), grade(55), grade(10))
	next := counter(3)
	next()
	fmt.Println(next(), next())
}
