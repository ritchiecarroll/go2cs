package main

import (
	"errors"
	"fmt"
	"strings"
)

type closer struct{ log *[]string }

func (c closer) Close() error { *c.log = append(*c.log, "closed"); return errors.New("late") }

func onlyNil(log *[]string) {
	defer func(s string) error { *log = append(*log, s); return nil }("nil")
	defer func(c closer) error {
		if err := c.Close(); err != nil {
			return fmt.Errorf("w: %w", err)
		}
		return nil
	}(closer{log})
	defer func(s string, n int) (string, error) { *log = append(*log, strings.Repeat(s, n)); return s, nil }("r", 2)
	defer func(n int) any {
		if n > 1 {
			return n
		}
		return "s"
	}(1)
	defer func(n int) *closer { return nil }(1)
	defer func(n int) []int { return nil }(1)
	defer func(n int) int64 { return 1 }(1)
	defer func(n int) (r error) { r = errors.New("x"); *log = append(*log, r.Error()); return }(1)
	defer func(n int) fmt.Stringer { panic("in deferred") }(1)
	defer func(n int) error { *log = append(*log, fmt.Sprint(recover())); return nil }(1)
}
