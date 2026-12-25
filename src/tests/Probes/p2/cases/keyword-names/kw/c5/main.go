// An exported func whose parameter is an ANONYMOUS interface: the lifted interface is public, as the
// method taking it is (CS0051 when the lift stayed internal). An unexported func's lift stays internal.

package main

import "fmt"

type named struct{ n string }

func (v named) lock() string  { return "name:" + v.n }
func (v named) event() string { return "label:" + v.n }

// Report takes an anonymous interface, the go-cmp `Reporter(r interface{...})` shape.
func Report(r interface {
	lock() string
	event() string
}) string {
	return r.lock() + "," + r.event()
}

func report(r interface{ event() string }) string { return r.event() }

func main() {
	fmt.Println(Report(named{"a"}))
	fmt.Println(report(named{"b"}))
}
