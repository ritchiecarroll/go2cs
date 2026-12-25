package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](e E) string {
	var x any = e
	_, ok := x.(*plain)
	return fmt.Sprint(ok, e.Error())
}

func main() {
	fmt.Println(outer(&plain{"a"}))
}
