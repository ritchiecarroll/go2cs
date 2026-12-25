package main

import "fmt"

func add[T any](s string, opts *T) (string, error) { return fmt.Sprint(s, *opts), nil }

func check(u, r, d string) (string, error) {
	u, err := add(u, &struct {
		Ref  string `url:"ref"`
		Path string `url:"path"`
	}{Ref: r, Path: d})
	if err != nil {
		return "", err
	}
	return u, nil
}

func main() { fmt.Println(check("u", "r", "d")) }
