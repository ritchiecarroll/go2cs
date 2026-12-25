package main

import "fmt"

func main() {
	names := map[string]map[any]string{"en": {}}
	names["en"][1] = "one"
	one := 1
	name, ok := names["en"][one]
	fmt.Println(name, ok)
	for k := range names["en"] {
		fmt.Printf("%T\n", k)
	}
	flat := map[any]string{}
	flat[1] = "one"
	fmt.Println("flat", flat[one])
}
