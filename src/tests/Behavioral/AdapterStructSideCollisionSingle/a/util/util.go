package util

import "fmt"

// Kind adapts to an interface BY VALUE.
type Kind uint8

func (k Kind) Show() string { return fmt.Sprintf("a:%d", uint8(k)) }

// Clock adapts to an interface BY POINTER.
type Clock struct {
	Ticks int
}

func (c *Clock) Name() string { return fmt.Sprintf("a clock %d", c.Ticks) }
