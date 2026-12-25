package deep

type Core struct {
	Level int
	Names [2]string
}

func (c *Core) Up() { c.Level++ }
