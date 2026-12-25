package main

import (
	"encoding/json"
	"fmt"
)

type Server struct{ Name string }

func (r *Server) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Name string `json:"name"`
	}
	var s struct {
		tmp
		ID any
	}
	err := json.Unmarshal(b, &s)
	r.Name = s.Name
	return err
}

type Volume struct{ Name string }

func (v *Volume) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Name string `json:"label"`
	}
	var s struct {
		tmp
		ID any
	}
	err := json.Unmarshal(b, &s)
	v.Name = s.Name
	return err
}

func main() {
	var a Server
	var v Volume
	fmt.Println(json.Unmarshal([]byte(`{"ID":1,"name":"web"}`), &a), a.Name)
	fmt.Println(json.Unmarshal([]byte(`{"ID":2,"label":"disk","name":"wrong"}`), &v), v.Name)
}
