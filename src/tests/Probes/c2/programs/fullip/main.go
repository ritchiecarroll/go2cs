package main

import (
	"encoding/json"
	"fmt"
	"net"
)

func main() {
	ip := net.IPv4(192, 0, 2, 1).To4()
	fmt.Println(ip[:4:4])
	raw := json.RawMessage(`{"a":1}`)
	out, err := json.Marshal(map[string]any{"v": raw[:len(raw):len(raw)]})
	fmt.Println(string(out), err)
}
