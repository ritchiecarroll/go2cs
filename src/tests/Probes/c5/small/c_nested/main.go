package main

import "fmt"

func main() { m := map[string]map[string]int{"x": {}}; m["x"]["k"]++; m["x"]["k"] += 2; fmt.Println(m) }
