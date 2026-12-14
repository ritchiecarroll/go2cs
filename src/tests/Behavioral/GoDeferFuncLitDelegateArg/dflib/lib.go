// Package dflib declares named func types in ANOTHER package, so a cast to one must be
// spelled through the importer's alias.
package dflib

import "fmt"

// ConditionFunc mirrors apimachinery's wait.ConditionFunc.
type ConditionFunc func() (bool, error)

// Status is a named result type the importer must alias in a lambda's return type.
type Status int

type StatusFunc func() Status

func Poll(name string, c ConditionFunc, done chan struct{}) {
	ok, err := c()
	fmt.Println(name, ok, err)
	close(done)
}

func Report(f StatusFunc, done chan struct{}) {
	fmt.Println("status", f())
	close(done)
}

func ReportPlain(f func() Status, done chan struct{}) {
	fmt.Println("status plain", f())
	close(done)
}
