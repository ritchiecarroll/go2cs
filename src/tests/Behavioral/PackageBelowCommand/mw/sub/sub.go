package sub

// Greet is called from the module's root program and from the command above this package.
func Greet(who string) string { return "hello " + who }

// Counter is a type a deeper package uses.
type Counter struct{ N int }

func (c *Counter) Add(d int) { c.N += d }
