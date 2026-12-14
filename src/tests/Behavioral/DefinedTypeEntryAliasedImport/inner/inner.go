// Package inner declares a counter that meta's List embeds by pointer, so its methods are promoted from a THIRD package.
package inner

type Counter struct{ N int }

func (c *Counter) Inc() int { c.N++; return c.N }

func (c Counter) Value() int { return c.N }
