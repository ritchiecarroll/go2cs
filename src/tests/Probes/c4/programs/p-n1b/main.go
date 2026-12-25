package main

import (
	"fmt"
	"net/netip"
	"time"
)


func show[T fmt.Stringer](v T) string { return v.String() }
func all[T fmt.Stringer](vs ...T) (out []string) {
	for _, v := range vs {
		out = append(out, v.String())
	}
	return
}

type box[T fmt.Stringer] struct{ v T }

func (b box[T]) String() string { return "box " + b.v.String() }

func main() {
	fmt.Println(show(3*time.Second), all(time.Second, 2*time.Minute))
	fmt.Println(show(time.March), show(time.Saturday), box[time.Duration]{5}, show(box[time.Month]{4}))
	fmt.Println(show(netip.MustParseAddr("1.2.3.4")), show(time.UTC))
}
