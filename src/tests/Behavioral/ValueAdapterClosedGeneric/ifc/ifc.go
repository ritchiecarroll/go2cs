// Package ifc declares a generic interface and a plain one whose simple name matches main's generic Source.
package ifc

type Getter[T any] interface{ Now() T }

type Source interface{ Name() string }
