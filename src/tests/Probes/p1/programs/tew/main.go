package main

import (
	"encoding/json"
	"fmt"

	"example.com/tew/lib"
)

type APIError struct{ Msg string }

func (a *APIError) Error() string { return "api: " + a.Msg }

type failure interface{ error }

func show[T error](e T) string { return e.Error() }

func parse[T failure](raw []byte) error {
	var e T
	if err := json.Unmarshal(raw, &e); err != nil {
		return err
	}
	return e
}

func main() {
	e := &APIError{"a"}
	fmt.Println(show[error](e), lib.Show[error](e), lib.ShowF(e))
	err := parse[*APIError]([]byte(`{"Msg":"b"}`))
	fmt.Printf("%T %v\n", err, err)
	err = lib.Parse[*APIError]([]byte(`{"Msg":"c"}`))
	fmt.Printf("%T %v\n", err, err)
}
