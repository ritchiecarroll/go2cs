package main

import "fmt"

// A defined struct type whose OWN method is named Value (driver.Valuer's shape).
type Price struct{ Amount int }

type Money Price

func (m Money) Value() (int, error) { return m.Amount * 100, nil }

type Valuer interface{ Value() (int, error) }

func main() {
	v, _ := Money{Amount: 4}.Value()
	var vr Valuer = Money{Amount: 5}
	w, _ := vr.Value()
	fmt.Println("money", v, w)
}
