// The sample program for github.com/itchyny/timefmt-go v0.1.8: one fixed time formatted and two texts parsed, so its output is
// the same on every run and every host.
package main

import (
	"fmt"
	"time"

	"github.com/itchyny/timefmt-go"
)

func main() {
	t := time.Date(2026, time.December, 24, 15, 4, 5, 123456789, time.UTC)
	for _, f := range []string{"%Y-%m-%d %H:%M:%S", "%a %d %b %Y %I:%M %p", "%j %U %u %s", "%f %z %Z", "%%|%5d|%-d"} {
		fmt.Printf("%q => %q\n", f, timefmt.Format(t, f))
	}
	p, err := timefmt.Parse("2026/12/24 08:09:10 +0900", "%Y/%m/%d %H:%M:%S %z")
	fmt.Println(p, err)
	_, err = timefmt.Parse("nope", "%Y")
	fmt.Println(err)
}
