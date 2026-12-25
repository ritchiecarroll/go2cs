package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func build() *cli.Command {
	return &cli.Command{
		Name:  "greet",
		Usage: "fight the loneliness!",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "lang", Aliases: []string{"l"}, Value: "english", Usage: "language for the greeting", Sources: cli.EnvVars("GREET_LANG")},
			&cli.DurationFlag{Name: "wait", Value: 2 * time.Second},
			&cli.StringSliceFlag{Name: "tag"},
			&cli.BoolFlag{Name: "loud"},
		},
		Commands: []*cli.Command{
			{Name: "add", Aliases: []string{"a"}, Usage: "add a task to the list", Action: func(ctx context.Context, cmd *cli.Command) error {
				fmt.Println("added task:", cmd.Args().First())
				return nil
			}},
			{Name: "template", Aliases: []string{"t"}, Usage: "options for task templates", Commands: []*cli.Command{
				{Name: "remove", Usage: "remove an existing template", Flags: []cli.Flag{&cli.IntFlag{Name: "n", Required: true}}, Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Println("removed:", cmd.Args().Slice(), cmd.Int("n"))
					return nil
				}},
			}},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			name := "Nefertiti"
			if cmd.NArg() > 0 {
				name = cmd.Args().Get(0)
			}
			if cmd.String("lang") == "spanish" {
				fmt.Println("Hola", name)
			} else {
				fmt.Println("Hello", name, cmd.Duration("wait"), cmd.StringSlice("tag"), cmd.Bool("loud"), cmd.IsSet("tag"))
			}
			return nil
		},
		ExitErrHandler: func(ctx context.Context, cmd *cli.Command, err error) {},
		Writer:         os.Stdout, ErrWriter: os.Stdout,
	}
}

func main() {
	os.Setenv("GREET_LANG", "spanish")
	fmt.Println(build().Run(context.Background(), []string{"greet", "Ann"}))
	os.Unsetenv("GREET_LANG")
	for _, args := range [][]string{{}, {"--help"}, {"-l", "english", "--tag", "a", "--tag=b,c", "--loud", "--wait", "1m30s", "Bob"}, {"add", "milk"}, {"a", "--help"}, {"template", "remove", "--n", "3", "x", "y"}, {"t", "remove", "x"}, {"t"}, {"--nope"}, {"--wait", "soon"}} {
		fmt.Println("$", args)
		if err := build().Run(context.Background(), append([]string{"greet"}, args...)); err != nil {
			fmt.Println("error:", err)
		}
	}
}
