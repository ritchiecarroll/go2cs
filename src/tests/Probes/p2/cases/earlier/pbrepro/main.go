package main

import (
	"fmt"

	"pbrepro/lib"
)

type extensionTypeDescriptor struct {
	lib.ExtensionDescriptor
	xi int
}

func (x *extensionTypeDescriptor) Type() int { return x.xi }
func (x *extensionTypeDescriptor) Descriptor() lib.ExtensionDescriptor {
	return x.ExtensionDescriptor
}

func main() {
	var d lib.ExtensionTypeDescriptor = &extensionTypeDescriptor{lib.FD{N: 7}, 3}
	fmt.Println(d.FullName(), d.IsPlaceholder(), d.Number(), d.Type(), d.Descriptor().Number())
}
