package lib

type Speaker interface{ Speak() string }

type Dog struct{ N string }

func (d Dog) Speak() string { return "dog " + d.N }

type Cat struct{ N string }

func (c *Cat) Speak() string { return "cat " + c.N }

type Pair[T any] interface{ Get() T }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }
