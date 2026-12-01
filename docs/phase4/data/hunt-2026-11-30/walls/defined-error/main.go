package main

import (
	"errors"
	"fmt"
)

// moby/go-archive: a defined interface type over the predeclared error interface.
type breakoutError error

func check(bad bool) error {
	if bad {
		return breakoutError(fmt.Errorf("invalid link %q", "x"))
	}
	return nil
}

func main() {
	err := check(true)
	var be breakoutError
	fmt.Println(err, errors.As(err, &be), be != nil, check(false) == nil)
}
