// Package iface spells the identical struct and reuses rf's lift of it, the role protoiface plays.
package iface

import "AnonInterfaceTransitiveLift/rf"

type Input = struct {
	Resolver interface {
		FindByName(name rf.FullName) (int, error)
	}
	Depth int
}
