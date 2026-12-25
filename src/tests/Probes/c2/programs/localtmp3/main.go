package main

import (
	"encoding/json"
	"fmt"
)

type Server struct{ Name string }

func (r *Server) UnmarshalJSON(b []byte) error {
	type tmp struct{ Value string }
	var s struct {
		tmp
		ID any
	}
	err := json.Unmarshal(b, &s)
	r.Name = fmt.Sprintf("%v %+v", s.ID, s.tmp)
	return err
}

type Volume struct{ Name string }

func (r *Volume) UnmarshalJSON(b []byte) error {
	type tmp struct{ Size int }
	var s struct {
		tmp
		ID any
	}
	err := json.Unmarshal(b, &s)
	r.Name = fmt.Sprintf("%v %+v", s.ID, s.tmp)
	return err
}

func main() {
	var a Server
	var v Volume
	fmt.Println(json.Unmarshal([]byte(`{"ID":1,"Value":"x"}`), &a), a.Name)
	fmt.Println(json.Unmarshal([]byte(`{"ID":2,"Size":40}`), &v), v.Name)
}
