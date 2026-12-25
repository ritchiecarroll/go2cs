package io

// Reader shares its name, and its package's name, with the standard library's io.Reader.
type Reader interface {
	Read(p []byte) (int, error)
}
