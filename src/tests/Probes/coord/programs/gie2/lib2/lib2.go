package lib2

type Gi[T any] interface{ Get() T }

type gi[T any] interface{ Get() T }

type Im struct{ V int }

func (m Im) Get() int { return m.V }

type X struct{ Gi[int] }

type Y struct{ gi[int] }

func NewX(v int) X { return X{Im{v}} }

func NewY(v int) Y { return Y{Im{v}} }
