// Package iface declares an interface that another package names System with an alias.
package iface

import "fmt"

type System interface {
	Name() string
	fmt.Stringer
}

type Impl int

func (i Impl) Name() string   { return "impl" }
func (i Impl) String() string { return fmt.Sprint("impl ", int(i)) }
func (i *Impl) Up()           { *i++ }
