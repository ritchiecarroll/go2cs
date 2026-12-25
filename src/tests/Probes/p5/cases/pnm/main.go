package main

import (
	"example.com/pnm/uappend"
	"example.com/pnm/uarray"
	"example.com/pnm/ubool"
	"example.com/pnm/ubuiltin"
	"example.com/pnm/ubyte"
	"example.com/pnm/uchannel"
	"example.com/pnm/ucomplex128"
	"example.com/pnm/uerror"
	"example.com/pnm/uint"
	"example.com/pnm/ulen"
	"example.com/pnm/unil"
	"example.com/pnm/uobject"
	"example.com/pnm/urune"
	"example.com/pnm/uslice"
	"example.com/pnm/usstring"
	"example.com/pnm/ustring"
	"example.com/pnm/uuint16"
	"example.com/pnm/uuint8"
	"example.com/pnm/uuintptr"
)

func main() {
	uerror.Do([]byte("x"), 'r', nil)
	uslice.Do([]byte("x"), 'r', nil)
	uarray.Do([]byte("x"), 'r', nil)
	uchannel.Do([]byte("x"), 'r', nil)
	urune.Do([]byte("x"), 'r', nil)
	ubyte.Do([]byte("x"), 'r', nil)
	uuint8.Do([]byte("x"), 'r', nil)
	ustring.Do([]byte("x"), 'r', nil)
	uuint16.Do([]byte("x"), 'r', nil)
	uint.Do([]byte("x"), 'r', nil)
	uuintptr.Do([]byte("x"), 'r', nil)
	ucomplex128.Do([]byte("x"), 'r', nil)
	unil.Do([]byte("x"), 'r', nil)
	ulen.Do([]byte("x"), 'r', nil)
	uappend.Do([]byte("x"), 'r', nil)
	ubuiltin.Do([]byte("x"), 'r', nil)
	uobject.Do([]byte("x"), 'r', nil)
	usstring.Do([]byte("x"), 'r', nil)
	ubool.Do([]byte("x"), 'r', nil)
}
