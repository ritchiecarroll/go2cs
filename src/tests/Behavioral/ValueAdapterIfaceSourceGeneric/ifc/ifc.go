// Package ifc declares a generic interface whose closed instantiations are the SOURCE of interface-to-interface
// conversions in main, and a plain one for the control arm.
package ifc

type Getter[T any] interface {
	Get() T
	Name() string
}

type Plain interface{ Get() string }
