package lib

import "fmt"

type Namer interface{ Name() string }

type Item struct{ ID int }

func (i Item) Name() string { return fmt.Sprint("item", i.ID) }
