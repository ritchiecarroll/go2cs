package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type System struct{ Name string }

func (s *System) Up(d time.Duration) (string, error) {
	if s.Name == "" {
		return "", errors.New("none")
	}
	return strings.ToUpper(s.Name) + d.String(), nil
}

type Fn func(System) error

func run(f Fn) error { return f(System{"r"}) }

func main() {
	defer func() { fmt.Println(recover()) }()
	s := &System{"a"}
	fmt.Println(s.Up(time.Second))
	fmt.Println((&System{}).Up(0))
	fmt.Println(run(func(s System) error { return fmt.Errorf("e %s", s.Name) }))
	c := make(chan System, 1)
	go func() { c <- *s }()
	fmt.Println(<-c, len(os.Args) > 0)
	m := map[System]func() int{*s: func() int { return 1 }}
	fmt.Println(m[*s]())
	var a []int
	_ = a[3]
}
