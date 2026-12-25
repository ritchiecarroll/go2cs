package main

import "fmt"

// gorm's clause shape: a struct with a Value field, and a defined type over it.
type Eq struct {
	Column any
	Value  any
}

func (eq Eq) Build() string { return fmt.Sprint(eq.Column, "=", eq.Value) }

type Gt Eq

func (gt Gt) Build() string { return fmt.Sprint(gt.Column, ">", gt.Value) }

func main() {
	fmt.Println(Eq{"a", 1}.Build(), Gt{"b", 2}.Build())
	g := Gt(Eq{"c", 3})
	fmt.Println(g.Value)
}

// Sibling: a defined struct type whose OWN method is named Value (driver.Valuer's shape).
type Price struct{ Amount int }

type Money Price

func (m Money) Value() (int, error) { return m.Amount * 100, nil }

func init() {
	v, _ := Money{Amount: 4}.Value()
	fmt.Println("money", v)
}
