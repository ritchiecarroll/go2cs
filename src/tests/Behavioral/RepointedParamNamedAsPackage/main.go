// RepointedParamNamedAsPackage gives a new pointer to a pointer parameter that is named like the package of its type, as
// graphql-go's `if source == nil { source = node.GetLoc().Source }` does with a parameter `source *source.Source`. The body
// reads the parameter under another name, and the statement that follows the assignment used the package's (CS0118).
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

func (x *box) set(strings *strings.Builder) {
	strings, x.b = other("two"), strings
	x.b.WriteString(strings.String())
}

func deferred(strings *strings.Builder) (out string) {
	defer func() { out = strings.String() }()
	strings = other("late")
	return "x"
}

func defined(strings *strings.Builder) (string, int) {
	strings, n := other("defined"), 7
	return strings.String(), n
}

func received(strings *strings.Builder, c chan *strings2) string {
	select {
	case strings = <-c:
		return strings.String()
	default:
		return "nothing: " + strings.String()
	}
}

type strings2 = strings.Builder

func ranged(strings *strings.Builder, all []*strings2) (out string) {
	for _, strings = range all {
		out += strings.String()
	}

	return out + strings.String()
}

type ring struct {
	next *ring
	name string
}

// The parameter in the clauses of a loop.
func walked(time *time.Time, step int) (total int) {
	for time = after(time, step); time != nil; time = after(time, step) {
		total += time.YearDay()
	}

	return total
}

func after(t *time.Time, step int) *time.Time {
	if next := t.AddDate(0, 0, step); next.Year() == t.Year() {
		return &next
	}

	return nil
}

func (r *ring) last() string {
	for r.next != nil {
		r = r.next
	}

	return r.name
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

	fmt.Println(defined(b))

	c := make(chan *strings.Builder, 1)
	fmt.Println(received(b, c))
	c <- other("sent")
	fmt.Println(received(b, c), ranged(b, []*strings.Builder{other("1"), other("2")}))
	fmt.Println(walked(&t, 100), (&ring{&ring{nil, "end"}, "start"}).last())
}
