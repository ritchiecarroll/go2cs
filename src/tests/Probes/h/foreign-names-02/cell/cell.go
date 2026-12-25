package cell

import "example.com/alias2/tty"

// Tty is another package's interface under a second name.
type Tty = tty.Tty

func Run(t Tty) error { return t.Start() }
