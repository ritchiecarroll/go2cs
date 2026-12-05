// Package reg holds the concrete resolver, the role protoregistry plays.
package reg

import "AnonInterfaceTransitiveLift/rf"

type Types struct{ base int }

func (t *Types) FindByName(name rf.FullName) (int, error) { return t.base + len(name), nil }

var Global = &Types{base: 40}
