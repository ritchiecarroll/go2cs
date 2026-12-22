// Package mid embeds lib's types in types of its own, for a third package to use.
package mid

import "ForeignUnexportedPromotion/lib"

// Option is one embed away from lib's methods.
type Option struct {
	lib.NamedOption
	Level int
}

// Counted holds its counter by pointer.
type Counted struct{ *lib.CountingOption }

// Deep is two embeds away from them.
type Deep struct{ Option }
