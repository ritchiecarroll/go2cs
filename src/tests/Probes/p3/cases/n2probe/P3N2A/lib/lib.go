package lib

// Counter's methods have pointer receivers.
type Counter struct{ N int }

func (c *Counter) Add(d int) { c.N += d }

func (c *Counter) Report(out chan<- int) { out <- c.N }
