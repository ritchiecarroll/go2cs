package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func main() {
	run := func(args ...string) {
		cmd := &cli.Command{
			Name:   "greet",
			Writer: os.Stdout,
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "lang", Value: "en", Usage: "language", Aliases: []string{"l"}},
				&cli.IntFlag{Name: "times", Value: 1},
				&cli.BoolFlag{Name: "loud"},
				&cli.DurationFlag{Name: "wait"},
				&cli.StringSliceFlag{Name: "tag"},
				&cli.StringMapFlag{Name: "kv"},
			},
			Commands: []*cli.Command{{Name: "sub", Action: func(ctx context.Context, c *cli.Command) error {
				fmt.Println("sub", c.String("lang"), c.Args().Slice())
				return nil
			}}},
			Action: func(ctx context.Context, c *cli.Command) error {
				fmt.Println(c.String("l"), c.Int("times"), c.Bool("loud"), c.Duration("wait") == 2*time.Second, c.StringSlice("tag"), c.StringMap("kv"), c.IsSet("lang"), c.Args().Slice())
				return nil
			},
			ErrWriter:      os.Stdout,
			ExitErrHandler: func(context.Context, *cli.Command, error) {},
		}
		fmt.Println("err:", cmd.Run(context.Background(), append([]string{"greet"}, args...)))
	}
	run()
	run("-l", "fr", "--times=3", "--loud", "--wait", "2s", "--tag", "a", "--tag", "b,c", "--kv", "x=1", "rest", "of")
	run("--lang", "de", "sub", "one")
	run("--times", "many")
	run("--help")
}
