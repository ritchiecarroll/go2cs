package main

import (
	"fmt"
	"strings"
	"time"
)

type Option func(o *[]string) error

func captured(strings ...string) Option {
	return func(o *[]string) error {
		if len(strings) > 1 {
			*o = append(*o, strings[1])
		}
		*o = append(*o, strings...)
		return nil
	}
}

func direct(strings ...string) int { return len(strings) }

func plain(time string) func() string { return func() string { return time + "!" } }

func changed(strings ...string) func() []string {
	strings = append(strings, "end")
	return func() []string { strings[0] = "first"; return strings }
}

func ranged(time ...int) (total int) {
	defer func() { total += len(time) }()
	for _, t := range time {
		total += t
	}
	return
}

type host struct{ names []string }

func (h *host) add(strings ...string) func() {
	return func() { h.names = append(h.names, strings...) }
}

func mixed(fmt string, time ...any) func() int { return func() int { return len(fmt) + len(time) } }

func passed(strings ...string) func() Option { return func() Option { return captured(strings...) } }

func main() {
	var o []string
	fmt.Println(captured("a", "b")(&o), o, direct("x", "y"), plain("t")(), strings.ToUpper("z"), time.Second)
	fmt.Println(changed("q", "r")(), ranged(1, 2, 3), mixed("abc", 1, 2)())
	h := &host{}
	h.add("m", "n")()
	fmt.Println(h.names, passed("p")()(&o), o)
	lit := func(strings ...string) func() int { return func() int { return len(strings) } }
	fmt.Println(lit("1", "2")())
}
