package lib

import "fmt"

type Meta struct{ V int }

func (m Meta) String() string { return fmt.Sprint("meta", m.V) }

var count int

func init() { count = 41 }

func Count() int { count++; return count }
