package main

import (
	"fmt"
	"strings"
	"time"
)

func reassign(strings *strings.Builder, more []string) string {
	if strings == nil {
		for _, m := range more {
			if len(m) > 1 {
				strings = other(m)
				break
			}
		}
	}
	return strings.String()
}

func other(s string) *strings.Builder { b := &strings.Builder{}; b.WriteString(s); return b }

func plainAssign(time *time.Time, u *time.Time) int {
	time = u
	time2 := time
	return time2.Year() + time.YearDay()
}

func captured(strings *strings.Builder) func() string {
	strings = other("cap")
	return func() string { strings = other(strings.String() + "!"); return strings.String() }
}

func addressed(strings *strings.Builder) string {
	p := &strings
	*p = other("addr")
	return strings.String()
}

type box struct{ b *strings.Builder }

func (x *box) set(strings *strings.Builder) { strings, x.b = other("two"), strings; x.b.WriteString(strings.String()) }

func deferred(strings *strings.Builder) (out string) {
	defer func() { out = strings.String() }()
	strings = other("late")
	return "x"
}

func main() {
	b := other("b")
	fmt.Println(reassign(nil, []string{"a", "bb"}), reassign(b, nil))
	t, u := time.Unix(0, 0).UTC(), time.Unix(86400*400, 0).UTC()
	fmt.Println(plainAssign(&t, &u))
	f := captured(b)
	fmt.Println(f(), f(), addressed(b), deferred(b))
	x := &box{}
	x.set(b)
	fmt.Println(x.b)
}
