// A package-level type named error.
package main

import "fmt"

type error interface{ Fail() string }
type failure struct{}

func (failure) Fail() string { return "failed" }

func try() error { return failure{} }

func main() {
	var e error = failure{}
	fmt.Println(e.Fail(), try().Fail(), fmt.Sprintf("%T", e))
}
