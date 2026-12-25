package main

import (
	"encoding/json"
	"errors"
	"fmt"
)

type APIError struct {
	Msg string `json:"msg"`
}

func (a *APIError) Error() string { return "api: " + a.Msg }

func parse[T error](raw []byte) error {
	var e T
	if err := json.Unmarshal(raw, &e); err != nil {
		return err
	}
	return e
}

func main() {
	err := parse[*APIError]([]byte(`{"msg":"no"}`))
	var a *APIError
	fmt.Println(err, errors.As(err, &a), a.Msg)
	fmt.Printf("%T\n", err)
}
