package aliaslib

import "unicode"

// R16 names another package's struct through an alias, the shape of a forked package that re-exports a
// standard library type (`type IPNet = net.IPNet`).
type R16 = unicode.Range16

// Self names this package's own struct through an alias.
type Self = local

type local struct {
	N int
}
