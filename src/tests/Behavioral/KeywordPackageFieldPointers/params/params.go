// Package params is named by a C# keyword.
package params

type ChainConfig struct {
	ID    int
	Forks []string
}

func (c *ChainConfig) Add(s string) int { c.Forks = append(c.Forks, s); return len(c.Forks) }

type ClientConfig struct {
	ChainConfig
	Apis      []string
	Threshold int
	Hash      [4]byte
}

func (c *ClientConfig) Total() int { return c.ID + c.Threshold + len(c.Apis) }
