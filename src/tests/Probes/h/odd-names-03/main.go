package main

import "fmt"

func a(x any) string {
	switch nil := x.(type) {
	case int:
		return fmt.Sprint("int ", nil+1)
	case string:
		return "string " + nil
	default:
		return fmt.Sprint("other ", nil)
	}
}

func b(x any) string {
	switch true := x.(type) {
	case int:
		return fmt.Sprint("int ", true+1)
	default:
		return fmt.Sprint("other ", true)
	}
}

func c(x any) string {
	switch len := x.(type) {
	case int, string:
		return fmt.Sprint("either ", len)
	case []int:
		return fmt.Sprint("slice ", len[0])
	}
	return "none"
}

func main() {
	fmt.Println(a(1), a("s"), a(2.5))
	fmt.Println(b(1), b("s"))
	fmt.Println(c(1), c("s"), c([]int{4}), c(nil))
}

type stringer interface{ String() string }

type name struct{ s string }

func (n name) String() string { return n.s }

func d(x any) string {
	switch true := x.(type) {
	case stringer:
		return "stringer " + true.String()
	case func() int:
		return fmt.Sprint("func ", true())
	case [2]int:
		true[0] = 9
		return fmt.Sprint("array ", true)
	case nil:
		return fmt.Sprint("nil ", true == nil)
	}
	return "none"
}

func e(x any) string {
	switch nil := x.(type) {
	case stringer:
		return "stringer " + nil.String()
	case error, []int:
		return fmt.Sprint("either ", nil)
	}
	return "none"
}

func f(x any) int {
	switch nil := x.(type) {
	case int:
		p := &nil
		*p += 2
		return nil
	}
	return 0
}

func init() {
	fmt.Println(d(name{"n"}), d(func() int { return 3 }), d([2]int{1, 2}), d(nil), d(1))
	fmt.Println(e(name{"n"}), e([]int{1}), e(fmt.Errorf("x")), e(nil), f(4), f("s"))
}
