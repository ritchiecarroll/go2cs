package main

import (
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
)

type job struct{ ran chan string }

func (j job) Run() { j.ran <- "job" }

func main() {
	t := time.Date(2027, 2, 27, 23, 58, 30, 0, time.UTC)
	for _, s := range []string{"*/15 9-17 * * 1-5", "0 0 29 2 *", "@weekly", "@every 1h30m", "CRON_TZ=UTC 30 4 1,15 * *", "61 * * * *"} {
		x, err := cron.ParseStandard(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
		n := x.Next(t)
		fmt.Println(s, n.Format(time.RFC3339), x.Next(n).Format(time.RFC3339))
	}
	p := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	x, err := p.Parse("*/10 * * * * *")
	fmt.Println(x.Next(t).Second(), err)
	c := cron.New(cron.WithSeconds(), cron.WithChain(cron.Recover(cron.DiscardLogger)), cron.WithLocation(time.UTC))
	j := job{make(chan string, 4)}
	a, err := c.AddJob("* * * * * *", j)
	b, _ := c.AddFunc("@every 1s", func() { panic("caught") })
	fmt.Println(a, b, err, len(c.Entries()))
	c.Start()
	fmt.Println(<-j.ran)
	c.Remove(b)
	fmt.Println(len(c.Entries()), c.Entry(a).Valid(), c.Entry(b).Valid())
	<-c.Stop().Done()
	fmt.Println(c.Location())
}
