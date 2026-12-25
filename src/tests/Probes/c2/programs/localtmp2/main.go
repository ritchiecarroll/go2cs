package main

import (
	"encoding/json"
	"fmt"
)

type Server struct {
	Name string
}

func (r *Server) UnmarshalJSON(b []byte) error {
	type tmp Server
	var s struct {
		tmp
		ID any `json:"id"`
	}
	err := json.Unmarshal(b, &s)
	*r = Server(s.tmp)
	return err
}

type Volume struct {
	Size int
}

func (r *Volume) UnmarshalJSON(b []byte) error {
	type tmp Volume
	var s struct {
		tmp
		ID any `json:"id"`
	}
	err := json.Unmarshal(b, &s)
	*r = Volume(s.tmp)
	return err
}

func main() {
	var a Server
	var v Volume
	fmt.Println(json.Unmarshal([]byte(`{"id":1,"Name":"web"}`), &a), a.Name)
	fmt.Println(json.Unmarshal([]byte(`{"id":2,"Size":40}`), &v), v.Size)
}
