package main

import "fmt"

func main() {
	c := make(chan any)
	s := "text"
	go func(x any) { c <- x }("s")
	fmt.Println(<-c)
	go func(x any) { c <- x }(s)
	fmt.Println(<-c)
	go func(x any) { c <- x }(s + "!")
	fmt.Println(<-c)
	go func(x any) { c <- x }(5)
	fmt.Println(<-c)
	m := map[string]map[string]any{"server": {}}
	m["server"]["port"] = 8080
	m["server"]["ratio"] = 0.5
	m["server"]["name"] = "n"
	m["server"]["on"] = true
	port, ok := m["server"]["port"].(int)
	fmt.Println(port, ok)
	fmt.Printf("%T %T %T %T\n", m["server"]["port"], m["server"]["ratio"], m["server"]["name"], m["server"]["on"])
	fmt.Println(m["server"]["port"] == any(8080))
}
