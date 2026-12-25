// Review probe 7: the cost of assertions that miss, in a loop, and at program start.
package main

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type plain struct{ n int }

type named interface{ Name() string }

func count(values []any) (hits int) {
	for _, value := range values {
		if _, ok := value.(fmt.Stringer); ok {
			hits++
		}
		if _, ok := value.(named); ok {
			hits++
		}
		switch value.(type) {
		case error:
			hits++
		case fmt.Formatter:
			hits++
		}
	}
	return
}

func main() {
	values := []any{1, "s", plain{1}, &plain{2}, 2.5, errors.New("e"), []int{1}, map[string]int{}}
	fmt.Println("first", count(values))
	start := time.Now()
	total := 0
	for range 400000 {
		total += count(values)
	}
	fmt.Println("total", total)
	fmt.Fprintln(os.Stderr, "loop ms", time.Since(start).Milliseconds())
}
