package main

import "fmt"

func main() {
	config := map[string]map[string]any{"server": {}}
	config["server"]["port"] = 8080
	port, ok := config["server"]["port"].(int)
	fmt.Println(port, ok)
	fmt.Println(config["server"]["port"] == any(8080))
	fmt.Printf("%T\n", config["server"]["port"])
	flat := map[string]any{}
	flat["port"] = 8080
	_, ok = flat["port"].(int)
	fmt.Println("flat", ok)
	config["server"]["ratio"] = 1.5
	config["server"]["name"] = "a"
	r, ok := config["server"]["ratio"].(float64)
	s, ok2 := config["server"]["name"].(string)
	fmt.Println(r, ok, s, ok2)
}
