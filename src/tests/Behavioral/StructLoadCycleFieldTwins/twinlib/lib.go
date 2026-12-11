// Package twinlib declares a struct load cycle whose stored-apart field is named like its own struct, so a package
// importing it reads that field from the compiled library's metadata.
package twinlib

type Node struct {
	K   Kids
	Tag int
}

type Kids struct {
	Kids []Node
	N    int
}
