// Fix B emission probe: which frames keep the catch.
package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
)

var mu sync.Mutex

func plainUnlock() { mu.Lock(); defer mu.Unlock(); fmt.Println("plain") }

func recovers() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	panic("x")
}

func funcValue(f func()) { defer f(); fmt.Println("func value") }

func iface(c io.Closer) { defer c.Close(); fmt.Println("interface") }

func handler(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("%v", r)
	}
}

func namedRecoverer() (err error) { defer handler(&err); panic("y") }

func main() {
	plainUnlock()
	fmt.Println(recovers())
	funcValue(func() {})
	iface(io.NopCloser(strings.NewReader("")))
	fmt.Println(namedRecoverer())
}
