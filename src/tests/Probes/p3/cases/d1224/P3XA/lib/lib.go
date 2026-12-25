package lib

type Level int8
type Name string
type Count int

const Max = 100
const Pre = "x"
const Big = 1 << 40

func Second[T any](a, b T) T { return b }
