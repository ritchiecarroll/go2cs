package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func ch[E error](c chan E) string { return (<-c).Error() }

func main() {
	c := make(chan *plain, 1)
	c <- &plain{"a"}
	fmt.Println(ch(c))
}
