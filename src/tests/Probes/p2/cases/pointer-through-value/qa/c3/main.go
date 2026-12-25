package main

import (
	"encoding/json"
	"fmt"
)

type validator interface{ Validate() error }
type config struct {
	Name string
	N    int
}

func (c *config) Validate() error {
	if c.N == 0 {
		return fmt.Errorf("N is zero")
	}
	return nil
}

func load[T validator](data string, v T) (T, error) {
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		return v, err
	}
	return v, v.Validate()
}

func main() {
	c, err := load(`{"Name":"x","N":3}`, &config{})
	fmt.Println(c.Name, c.N, err)
	c, err = load(`{"Name":"y"}`, &config{})
	fmt.Println(c.Name, c.N, err)
}
