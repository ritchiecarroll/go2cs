package main

import "fmt"

type timeout struct{ op string }

func (t *timeout) Error() string { return t.op + " timed out" }

func main() {
	failures := map[string]map[string]error{"db": {}}
	failures["db"]["read"] = &timeout{"read"}
	fmt.Println(failures["db"]["read"])
}
