// Package iface lives in a folder whose name is not the package's name.
package iface

type Shower interface{ Show() string }

type Sized[T any] interface{ Size() T }
