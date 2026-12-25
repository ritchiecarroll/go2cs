package main

import (
	"encoding/json"
	"fmt"
)

type Poly struct{ Coordinates [][][2]float64 }

func dec(x [][2]int) [][2]int { fmt.Println(json.Unmarshal([]byte("[[1,2]]"), &x)); return x }

func main() {
	x := [][2]int(nil)
	fmt.Println(json.Unmarshal([]byte("[[1,2]]"), &x), x)
	fmt.Println(dec(nil))
	var p Poly
	fmt.Println(json.Unmarshal([]byte(`{"Coordinates":[[[1,2],[3,4]]]}`), &p), p)
}
