package lib

import "s6/lib2"

type One struct{ lib2.A1 }
type Twice struct {
	*lib2.A2
	lib2.A1
}
type TwiceV struct {
	lib2.A2v
	lib2.A1
}
type in struct{ lib2.A1 }
type Local struct {
	in
	lib2.A1
}
