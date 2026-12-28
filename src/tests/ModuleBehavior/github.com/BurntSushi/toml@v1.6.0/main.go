// The sample program for github.com/BurntSushi/toml v1.6.0: a struct both ways, keys left over, and an error with its place.
package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/BurntSushi/toml"
)

type config struct {
	Title  string
	Since  time.Time
	Server struct {
		Ports []int
		Rate  float64
	}
	Hosts []struct{ Name string }
}

func main() {
	var c config
	md, err := toml.Decode(`title = "go2cs"
since = 2026-12-26T08:00:00Z
spare = true
[server]
ports = [80, 443]
rate = 0.5
[[hosts]]
name = "a"
[[hosts]]
name = "b"
`, &c)
	fmt.Println(c.Title, c.Since.Year(), c.Server.Ports, c.Server.Rate, c.Hosts, md.Undecoded(), err)
	fmt.Println(toml.NewEncoder(os.Stdout).Encode(c))
	_, err = toml.Decode("a = 1\nb = [1, 2\nc = 3\n", &c)
	var pe toml.ParseError
	if errors.As(err, &pe) {
		fmt.Print(pe.Position.Line, "\n", pe.ErrorWithPosition())
	}
}
