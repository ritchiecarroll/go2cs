package main

import (
	"fmt"
	"log"
	"os"
	"sync/atomic"
	"time"

	"github.com/robfig/cron/v3"
)

func main() {
	base := time.Date(2026, 12, 24, 10, 7, 3, 0, time.UTC)
	for _, spec := range []string{"30 * * * *", "30 3-6,20-23 * * *", "CRON_TZ=Asia/Tokyo 30 04 * * *", "@hourly", "@every 1h30m", "0 0 29 2 *", "*/15 9-17 * * MON-FRI", "@yearly", "61 * * * *", "* * *", "@nope", "@every x"} {
		s, err := cron.ParseStandard(spec)
		if err != nil {
			fmt.Println(spec, "error:", err)
			continue
		}
		t := base
		for range 3 {
			t = s.Next(t)
			fmt.Print(t.UTC().Format(time.RFC3339), " ")
		}
		fmt.Println(spec)
	}
	var ticks, skipped atomic.Int32
	done := make(chan struct{})
	c := cron.New(cron.WithSeconds(), cron.WithLocation(time.UTC), cron.WithChain(cron.Recover(cron.PrintfLogger(log.New(os.Stdout, "cron: ", 0))), cron.SkipIfStillRunning(cron.DiscardLogger)))
	id, err := c.AddFunc("* * * * * *", func() {
		if ticks.Add(1) == 2 {
			close(done)
		}
	})
	fmt.Println(id, err)
	id2, _ := c.AddFunc("@every 1s", func() { skipped.Add(1); time.Sleep(3 * time.Second) })
	fmt.Println(id2, len(c.Entries()))
	c.Start()
	<-done
	c.Remove(id)
	fmt.Println(len(c.Entries()), c.Entry(id).Valid(), c.Entry(id2).Valid(), skipped.Load())
	ctx := c.Stop()
	select {
	case <-ctx.Done():
		fmt.Println("stopped too early")
	default:
		fmt.Println("a job still runs")
	}
	<-ctx.Done()
	fmt.Println(ctx.Err())
	sec := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	s, err := sec.Parse("5 0 12 * * *")
	fmt.Println(s.Next(base), err)
}
