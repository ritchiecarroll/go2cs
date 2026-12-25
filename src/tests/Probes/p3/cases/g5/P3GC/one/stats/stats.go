package stats

import "fmt"

type Counter struct{ N int }

func (c Counter) String() string { return fmt.Sprint("counter ", c.N) }

type Shared struct{ S string }
