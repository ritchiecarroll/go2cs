package util

import "fmt"

type Sort uint16

func (k Sort) Show() string { return fmt.Sprintf("b:%d", uint16(k)) }
