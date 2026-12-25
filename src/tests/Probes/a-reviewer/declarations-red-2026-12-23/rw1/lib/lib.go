// Package lib embeds lib2's structs, so their fields are one level deeper for the next package.
package lib

import "rw1/lib2"

type Y1 struct{ lib2.F1 }
type Y2 struct{ lib2.F2 }
type Y3 struct{ lib2.F3 }
type Y4 struct{ lib2.F4 }
type Y5 struct{ lib2.F5[int] }
type Y6 struct {
	lib2.F5[int]
	int
	lib2.F3
}
