package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, time.February, 3, 4, 5, 6, 7000000, time.UTC)
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano, time.Kitchen, time.ANSIC, "2006-01-02 15:04:05.000", "Jan _2 Mon", "06/1/2 3PM .999", time.DateTime, time.RFC1123Z} {
		fmt.Println(t.Format(layout))
	}
	fmt.Println(t, t.Unix(), t.Weekday(), t.YearDay())
	for _, d := range []time.Duration{0, 1, 1500 * time.Millisecond, -90 * time.Minute, 36*time.Hour + 1, time.Duration(1<<63 - 1)} {
		fmt.Println(d, d.Hours(), d.Round(time.Second), d.Truncate(time.Minute))
	}
	u := time.Unix(0, 0).UTC()
	fmt.Println(u, u.IsZero(), time.Time{}.IsZero(), time.Time{})
	p, err := time.Parse("2006-01-02", "2026-13-01")
	fmt.Println(p, err)
	q, err := time.ParseDuration("1h2m3.5s")
	fmt.Println(q, err)
	fmt.Println(t.Add(-24*time.Hour).Format(time.DateOnly), t.Sub(u).Hours() > 0, t.AddDate(0, 1, 30).Format(time.DateOnly))
}
