package lib

type cfg struct{ Name string }

type option interface{ apply(*cfg) }

type WithName struct{ N string }

func (w WithName) apply(c *cfg) { c.Name = w.N }

func New(opts ...option) string {
	c := &cfg{"none"}
	for _, o := range opts {
		o.apply(c)
	}
	return c.Name
}
