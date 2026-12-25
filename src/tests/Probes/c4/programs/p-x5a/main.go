package main

import "fmt"

func fa() any { return []struct{ X int }{{1}} }
func fp() any { return &struct{ X int }{1} }

func main() {
	_, ok := fa().([]struct{ X int })
	_, ok2 := fp().(*struct{ X int })
	fmt.Println(ok, ok2)
}
