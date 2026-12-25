package main

import "io"

// The coverage lookups: a value of an interface converted to an interface it embeds.
func asReader(rwc io.ReadWriteCloser) io.Reader { return rwc } // foreign source interface

func localAsReader(rc localRC) io.Reader { return rc } // local source interface
