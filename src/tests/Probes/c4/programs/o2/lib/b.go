package lib

import "fmt"

type Adapter = fmt.Stringer
type Base struct{ Adapter }
