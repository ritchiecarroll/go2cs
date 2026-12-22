package main

import "fmt"

func nilGuard(x any) string {
	switch nil := x.(type) {
	case int:
		return fmt.Sprint("int ", nil+1)
	case string:
		return "string " + nil
	default:
		return fmt.Sprint("other ", nil)
	}
}

func trueGuard(x any) string {
	switch true := x.(type) {
	case int:
		return fmt.Sprint("int ", true+1)
	default:
		return fmt.Sprint("other ", true)
	}
}

func lenGuard(x any) string {
	switch len := x.(type) {
	case int, string:
		return fmt.Sprint("either ", len)
	case []int:
		return fmt.Sprint("slice ", len[0])
	}
	return "none"
}

func guards() {
	fmt.Println(nilGuard(1), nilGuard("s"), nilGuard(2.5))
	fmt.Println(trueGuard(1), trueGuard("s"))
	fmt.Println(lenGuard(1), lenGuard("s"), lenGuard([]int{4}), lenGuard(nil))
	moreGuards()
}

type stringer interface{ String() string }

type name struct{ s string }

func (n name) String() string { return n.s }

func trueForms(x any) string {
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

func nilForms(x any) string {
	switch nil := x.(type) {
	case stringer:
		return "stringer " + nil.String()
	case error, []int:
		return fmt.Sprint("either ", nil)
	}
	return "none"
}

func nilBoxed(x any) int {
	switch nil := x.(type) {
	case int:
		p := &nil
		*p += 2
		return nil
	}
	return 0
}

func moreGuards() {
	fmt.Println(trueForms(name{"n"}), trueForms(func() int { return 3 }), trueForms([2]int{1, 2}), trueForms(nil), trueForms(1))
	fmt.Println(nilForms(name{"n"}), nilForms([]int{1}), nilForms(fmt.Errorf("x")), nilForms(nil), nilBoxed(4), nilBoxed("s"))
}
