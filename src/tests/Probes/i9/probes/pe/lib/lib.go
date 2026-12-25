package lib

import "fmt"

func Try(x any) string {
	r := ""
	if i, ok := x.(interface{ Invoke(string) string }); ok {
		r += i.Invoke("dyn")
	}
	if i, ok := x.(interface{ Method() string }); ok {
		r += " " + i.Method()
	}
	if i, ok := x.(interface{ ToString() string }); ok {
		r += " " + i.ToString()
	}
	if _, ok := x.(interface{ Clone() int }); ok {
		r += " wrong clone"
	}
	if _, ok := x.(interface{ DynamicInvoke(...any) any }); ok {
		r += " wrong dynamic"
	}
	if _, ok := x.(interface{ GetInvocationList() []int }); ok {
		r += " wrong list"
	}
	return fmt.Sprint(r, "|")
}
