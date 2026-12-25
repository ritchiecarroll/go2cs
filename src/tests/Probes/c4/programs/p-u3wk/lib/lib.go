package lib

import "fmt"

type counter struct{ n int }

func (c counter) Read() int { return c.n }
func (c *counter) Inc()     { c.n++; fmt.Println("inc", c.n) }

type In struct{ *counter }

func New() *In { return &In{&counter{3}} }

type Plain struct{ counter }

func (c *counter) Bump() { c.n += 10 }
