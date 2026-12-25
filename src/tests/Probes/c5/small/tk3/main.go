package main

import "fmt"

func record[record any](v record) record { return v }

func main() { fmt.Println(record(1)) }
