package util

import "fmt"

type Kind uint16

func (k Kind) Show() string { return fmt.Sprintf("b:%d", uint16(k)) }
