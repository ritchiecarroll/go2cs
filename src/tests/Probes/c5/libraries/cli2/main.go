package main

import (
	"fmt"
	"os"
	"time"

	"github.com/urfave/cli/v2"
)

func build() *cli.App {
	return &cli.App{
		Name: "greet", Usage: "fight the loneliness!", Writer: os.Stdout, ErrWriter: os.Stdout, ExitErrHandler: func(*cli.Context, error) {},
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "lang", Aliases: []string{"l"}, Value: "english", Usage: "language for the greeting", EnvVars: []string{"GREET_LANG"}},
			&cli.DurationFlag{Name: "wait", Value: 2 * time.Second},
			&cli.StringSliceFlag{Name: "tag"},
			&cli.BoolFlag{Name: "loud"},
			&cli.IntFlag{Name: "n", Value: 3},
		},
		Commands: []*cli.Command{
			{Name: "add", Aliases: []string{"a"}, Usage: "add a task to the list", Action: func(c *cli.Context) error { fmt.Println("added task:", c.Args().First()); return nil }},
			{Name: "template", Usage: "options for task templates", Subcommands: []*cli.Command{
				{Name: "remove", Usage: "remove an existing template", Flags: []cli.Flag{&cli.Float64Flag{Name: "f", Required: true}}, Action: func(c *cli.Context) error {
					fmt.Println("removed:", c.Args().Slice(), c.Float64("f"))
					return nil
				}},
			}},
		},
		Action: func(c *cli.Context) error {
			name := "Nefertiti"
			if c.NArg() > 0 {
				name = c.Args().Get(0)
			}
			fmt.Println("Hello", name, c.String("lang"), c.Duration("wait"), c.StringSlice("tag"), c.Bool("loud"), c.Int("n"), c.IsSet("tag"))
			return nil
		},
	}
}

func main() {
	for _, args := range [][]string{{}, {"--help"}, {"-l", "spanish", "--tag", "a", "--tag=b,c", "--loud", "--wait", "1m30s", "-n", "0x10", "Bob"}, {"add", "milk"}, {"a", "--help"}, {"template", "remove", "--f", "1.5", "x", "y"}, {"template", "remove", "x"}, {"--nope"}, {"--wait", "soon"}} {
		fmt.Println("$", args)
		if err := build().Run(append([]string{"greet"}, args...)); err != nil {
			fmt.Println("error:", err)
		}
	}
}
