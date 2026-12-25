package cache

type Ctx struct{ n int }

func (c *Ctx) Close() error                { return nil }
func (c Ctx) Read(p []byte) (int, error) { return c.n, nil }
