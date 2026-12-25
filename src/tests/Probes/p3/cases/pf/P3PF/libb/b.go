package libb

import "P3PF/libc"

// Mid's Name is libc's field, one level down.
type Mid struct{ libc.Args }

// PMid reaches it through a pointer.
type PMid struct{ *libc.Args }

// DMid is a defined type over Mid.
type DMid Mid
