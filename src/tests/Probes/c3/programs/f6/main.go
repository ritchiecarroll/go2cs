package main

import "fmt"

func kind(v any) string {
	switch v.(type) {
	case struct {
		X int `json:"x"`
	}:
		return "tagged"
	}
	return "other"
}

func main() {
	fmt.Println(kind(struct {
		X int `json:"x"`
	}{1}))
}
