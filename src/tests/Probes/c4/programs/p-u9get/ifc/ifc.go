package ifc

type Getter[T any] interface{ Get() T }
type Ints struct{}

func (Ints) Get() []int { return []int{1} }

type Strs struct{}

func (Strs) Get() []string { return []string{"s"} }
