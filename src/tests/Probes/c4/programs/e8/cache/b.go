package cache

type Config struct{ N int }

func (c Config) Get() int { return c.N }
