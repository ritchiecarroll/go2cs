package lib

import "fmt"

type counter struct{ n int }

func (c *counter) Inc() { c.n++; fmt.Println("inc", c.n) }

type PtrIn struct{ *counter }

func New() *PtrIn { return &PtrIn{&counter{3}} }
