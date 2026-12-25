// VariadicNamedAsPackage has variadic parameters named like the package their type comes from, as nats.go's
// `func Secure(tls ...*tls.Config) Option`. The parameter is renamed in the body, and the slice made of its arguments was
// declared under the name it was written with, so nothing that read it built (CS0103).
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

// The slice is used only to pass it on.
func passed(time ...time.Duration) string { return direct(time...) }

// Its address is taken.
func first(time ...time.Duration) time2 {
	p := &time
	*p = append(*p, 7)
	return time2(len(time))
}

type time2 int

type host struct{}

func (host) add(time ...time.Duration) func() int { return func() int { return len(time) } }

func main() {
	b := &strings.Builder{}
	b.WriteString("go")
	var o options
	fmt.Println(Secure(b)(&o), o.b.String(), Secure(b, b)(&o), Secure()(&o), one(b)())
	fmt.Println(waits(time.Second, 5)(), direct(2), both(b, b), b, host{}.add(1, 2, 3)())
	fmt.Println(passed(3), first(1, 2))

	literal := func(time ...time.Duration) func() int { return func() int { return len(time) } }
	fmt.Println(literal(1, 2)())
}
