package main

import "fmt"

type Row []string
type Rows [][]string

func main() {
	var rows Rows
	rows = append(rows, Row{"y"})
	fmt.Println(rows)
}
