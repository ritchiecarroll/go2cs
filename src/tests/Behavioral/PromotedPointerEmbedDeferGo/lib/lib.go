package lib

// Counter's methods have pointer receivers; a struct of another package embeds *Counter.
type Counter struct{ N int }

func (c *Counter) Add(d int) { c.N += d }

func (c *Counter) Report(out chan<- int) { out <- c.N }
