package main

import (
	"fmt"
	"math/big"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/dustin/go-humanize/english"
)

func main() {
	for _, n := range []uint64{0, 999, 1024, 82854982, 1 << 40} {
		fmt.Println(humanize.Bytes(n), humanize.IBytes(n), humanize.Comma(int64(n)))
	}
	b, err := humanize.ParseBytes("42 MiB")
	fmt.Println(b, err)
	_, err = humanize.ParseBytes("x y")
	fmt.Println(err)
	t := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, d := range []time.Duration{time.Second, 90 * time.Minute, 30 * time.Hour, 24 * 400 * time.Hour} {
		fmt.Println(humanize.RelTime(t, t.Add(d), "ago", "from now"), humanize.Ordinal(int(d.Hours())))
	}
	fmt.Println(humanize.CustomRelTime(t, t.Add(time.Hour), "a", "b", []humanize.RelTimeMagnitude{{D: 2 * time.Hour, Format: "soon %s", DivBy: 1}}))
	x, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	fmt.Println(humanize.BigComma(x), humanize.BigBytes(x), humanize.FormatFloat("#,###.##", 12345.678), humanize.Ftoa(2.50))
	v, u := humanize.ComputeSI(2.2345e-12)
	fmt.Println(v, u, humanize.SI(0.00000000223, "M"))
	fmt.Println(english.Plural(2, "bus", ""), english.PluralWord(1, "person", "people"), english.OxfordWordSeries([]string{"a", "b", "c"}, "and"))
}
