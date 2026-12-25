package util

import "fmt"

type Kind uint8

func (k Kind) Show() string { return fmt.Sprintf("a:%d", uint8(k)) }
