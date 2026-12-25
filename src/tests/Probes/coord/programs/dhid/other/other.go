package other

import "example.com/dhid/lib"

// W has lib's hidden interface below an exported field, V below a hidden one.
type W struct{ lib.X }

type inner struct{ lib.X }

type V struct{ inner }

func NewW(s string) W { return W{lib.NewX(s)} }

func NewV(s string) V { return V{inner{lib.NewX(s)}} }
