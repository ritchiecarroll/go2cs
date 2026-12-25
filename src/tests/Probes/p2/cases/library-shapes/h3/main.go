package main

import "fmt"

type cmd struct{ n int }

func (c *cmd) Result() (int, error) { return c.n, nil }

type client interface {
	HSet(key string, values ...any) *cmd
}

type impl struct{}

func (impl) HSet(key string, values ...any) *cmd {
	fmt.Printf("%s %T %v\n", key, values[0], values[0])
	return &cmd{len(values)}
}

func set(c client, media string) error {
	_, err := c.HSet("a", "digest", media).Result()
	if err != nil {
		return err
	}
	_, err = c.HSet("b", "mediatype", media).Result()
	return err
}

func main() { fmt.Println(set(impl{}, "x")) }
