package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type options struct{ b *strings.Builder }

type Option func(*options) error

func Secure(strings ...*strings.Builder) Option {
	return func(o *options) error {
		if len(strings) > 1 {
			return errors.New("more than one")
		}
		if len(strings) == 1 {
			o.b = strings[0]
		}
		return nil
	}
}

func one(strings *strings.Builder) func() int { return func() int { return strings.Len() } }

func waits(time ...time.Duration) func() string { return func() string { return fmt.Sprint(time) } }

func direct(time ...time.Duration) string {
	time = append(time, 1)
	return fmt.Sprint(time)
}

func both(strings ...*strings.Builder) (n int) {
	defer func() { n = len(strings) }()
	for _, strings := range strings {
		strings.WriteString("+")
		func() { n += strings.Len() }()
	}
	return
}

type host struct{}

func (host) add(time ...time.Duration) func() int { return func() int { return len(time) } }

func main() {
	b := &strings.Builder{}
	b.WriteString("go")
	var o options
	fmt.Println(Secure(b)(&o), o.b.String(), Secure(b, b)(&o), Secure()(&o), one(b)())
	fmt.Println(waits(time.Second, 5)(), direct(2), both(b, b), b, host{}.add(1, 2, 3)())
}
