// Package storer stores through a header that another package made.
package storer

import (
	"go2cs/HeaderStoresHandedOn/header"
	"unsafe"
)

type box struct{ e *header.Eface }

func Copy(to, from *header.Eface)                           { *to = *from }
func Fields(to, from *header.Eface)                         { to.Rtype, to.Data = from.Rtype, from.Data }
func OneByOne(to, from *header.Eface)                       { to.Rtype = from.Rtype; to.Data = from.Data }
func Data(to *header.Eface, d unsafe.Pointer)               { to.Data = d }
func Kept(to, from *header.Eface)                           { b := box{to}; *b.e = *from }
func Clear(to *header.Eface)                                { *to = header.Eface{} }
func (b box) set(from *header.Eface)                        { b.e.Rtype = from.Rtype; b.e.Data = from.Data }
func Method(to, from *header.Eface)                         { box{to}.set(from) }
func InClosure(to, from *header.Eface)                      { func() { *to = *from }() }
func Moved(to *header.Eface, p *header.Plain) *header.Eface { p.A = nil; to.Data = p.B; return to }
