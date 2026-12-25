package main

import (
	"fmt"
	"math"
	"runtime/debug"
	"time"
	"strings"
)

func mulAdd(x, y, z float64) float64 { return x*y + z }

type E struct{ n int }

func (e E) Error() string { return "e" }

func main() {
	fmt.Println(mulAdd(0.1, 10, -1), math.FMA(0.1, 10, -1))
	bi, ok := debug.ReadBuildInfo()
	fmt.Println(ok, bi.Main.Path)
	var ks []string
	for _, s := range bi.Settings { ks = append(ks, s.Key+"="+s.Value) }
	fmt.Println(strings.Join(ks, " "))
	l, err := time.LoadLocation("Europe/Berlin")
	fmt.Println(l, err, time.Unix(0, 0).In(l))
	t := time.NewTimer(time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	fmt.Println(cap(t.C), t.Stop())
	debug.SetGCPercent(50)
	fmt.Println(debug.SetGCPercent(100))
}
