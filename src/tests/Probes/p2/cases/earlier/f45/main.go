package main

import (
	"fmt"

	"example.com/f45/conversion"
	fjson "example.com/f45/internal/golang/encoding/json"
	unet "example.com/f45/unet"
)

func main() {
	fmt.Println(conversion.New().Len())
	b, _ := fjson.Wrap([]byte(`{"a":1}`)).MarshalJSON()
	fmt.Println(string(b), unet.Loopback())
}
