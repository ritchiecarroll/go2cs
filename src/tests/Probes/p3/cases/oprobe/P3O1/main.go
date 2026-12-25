// Review probe: locals named nil in the positions the seat's row does not hold, and guards named after other
// predeclared names.
package main

import (
	"errors"
	"fmt"
	"reflect"
)

type rec struct {
	nil  int
	true bool
	v    string
}

func (r rec) total() int { return r.nil + 1 }

type cb func(nil int) int

type taker interface {
	take(nil string) string
}

type impl struct{}

func (impl) take(s string) string { return s + "!" }

func keys() string {
	nil := 3
	r := rec{nil, true, "k"}
	p := &rec{nil + 1, false, ""}
	m := map[int]string{nil: "three"}
	a := constKeys()
	r.nil++
	p.nil += nil
	q := &r.nil
	*q += 10
	return fmt.Sprint(r.nil, r.true, r.v, p.nil, m[3], a[3], r.total())
}

func constKeys() [5]int {
	const nil = 3
	return [5]int{nil: 7, nil + 1: 8}
}

func receiver() string {
	return fmt.Sprint(rec{4, true, ""}.viaNil(), (&rec{5, true, ""}).viaNilPtr())
}

func (nil rec) viaNil() int { return nil.nil * 2 }

func (nil *rec) viaNilPtr() int {
	nil.nil++
	return nil.nil
}

func localType() string {
	type nil struct{ v int }
	x := nil{4}
	var y any = x
	_, isIt := y.(nil)
	return fmt.Sprintf("%T %v %+v %s %s %v", x, x, x, reflect.TypeOf(x).Name(), reflect.TypeOf(x).String(), isIt)
}

func localFunc() int {
	nil := func(k int) int { return k * 3 }
	var c cb = nil
	return nil(2) + c(1)
}

func ranges() string {
	s := ""
	for nil, v := range []string{"a", "b"} {
		s += fmt.Sprint(nil, v)
	}
	for _, nil := range []int{7, 8} {
		s += fmt.Sprint(nil)
	}
	for nil := range 2 {
		s += fmt.Sprint(nil)
	}
	for nil := range map[string]bool{"k": true} {
		s += nil
	}
	return s
}

func channels() string {
	ch := make(chan int, 2)
	ch <- 4
	ch <- 5
	s := ""
	select {
	case nil := <-ch:
		s += fmt.Sprint(nil)
	}
	select {
	case nil, ok := <-ch:
		s += fmt.Sprint(nil, ok)
	}
	nil := <-func() chan int { c := make(chan int, 1); c <- 6; return c }()
	return s + fmt.Sprint(nil)
}

func closures() (out string) {
	nil := 1
	defer func() { out += fmt.Sprint(" deferred ", nil) }()
	add := func(k int) { nil += k }
	add(4)
	done := make(chan bool)
	go func() { nil *= 2; done <- true }()
	<-done
	var e error
	return fmt.Sprint(nil, e == error(nil2()))
}

func nil2() error { return nil }

func swaps() string {
	var (
		nil, other = 1, 2
	)
	nil, other = other, nil
	nil += other
	var p *int
	{
		nil := &other
		p = nil
	}
	return fmt.Sprint(nil, other, *p)
}

func labels() int {
	n := 0
nil:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue nil
			}
			if i == 2 {
				break nil
			}
			n++
		}
	}
	return n
}

func labelAndLocal() int {
	nil := 0
nil:
	for {
		nil++
		if nil > 2 {
			break nil
		}
	}
	return nil
}

func funcTypes() string {
	var c cb = func(nil int) int { return nil + 1 }
	var t taker = impl{}
	lit := func(nil ...string) int { return len(nil) }
	return fmt.Sprint(c(1), t.take("t"), lit("a", "b"))
}

func errs() string {
	nil := errors.New("named nil")
	var target error = nil
	return fmt.Sprint(errors.Is(target, nil), nil)
}

func guardNames(x any) string {
	s := ""
	switch int := x.(type) {
	case int:
		s += fmt.Sprint("int ", int+1)
	case string:
		s += "string " + int
	}
	switch string := x.(type) {
	case string:
		s += " string " + string
	case error:
		s += " error " + string.Error()
	}
	switch error := x.(type) {
	case error:
		s += " err " + error.Error()
	case fmt.Stringer:
		s += " stringer " + error.String()
	}
	switch any := x.(type) {
	case []any:
		s += fmt.Sprint(" anys ", len(any))
	case map[string]any:
		s += fmt.Sprint(" map ", len(any))
	}
	switch append := x.(type) {
	case []int:
		append = append[:1]
		s += fmt.Sprint(" ints ", append)
	}
	switch false := x.(type) {
	case bool:
		s += fmt.Sprint(" bool ", !false)
	}
	switch iota := x.(type) {
	case float64:
		s += fmt.Sprint(" float ", iota*2)
	}
	switch new := x.(type) {
	case *int:
		*new++
		s += fmt.Sprint(" ptr ", *new)
	}
	switch rune := 'r'; byte := x.(type) {
	case byte:
		s += fmt.Sprint(" byte ", byte+1, rune)
	}
	switch panic := x.(type) {
	case func():
		panic()
		s += " func"
	}
	switch uint8 := x.(type) {
	case uint16, uint32:
		s += fmt.Sprint(" either ", uint8)
	case nil:
		s += fmt.Sprint(" nil ", uint8 == nil)
	}
	return s
}

type named string

func (n named) String() string { return string(n) }

func main() {
	fmt.Println("01", keys())
	fmt.Println("02", receiver())
	fmt.Println("03", localType())
	fmt.Println("04", localFunc())
	fmt.Println("05", ranges())
	fmt.Println("06", channels())
	fmt.Println("07", closures())
	fmt.Println("08", swaps())
	fmt.Println("09", labels(), labelAndLocal())
	fmt.Println("10", funcTypes())
	fmt.Println("11", errs())
	k := 1
	for i, x := range []any{1, "s", errors.New("e"), named("n"), []any{1, 2}, map[string]any{"a": 1}, []int{1, 2}, true, 1.5, &k,
		byte(7), func() {}, uint16(3), nil} {
		fmt.Printf("12.%02d [%s]\n", i, guardNames(x))
	}
}
