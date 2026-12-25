package main

import (
	"encoding/json"
	"fmt"
)

type Server struct {
	ID   string
	Name string
}

func (r *Server) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Name string `json:"name"`
	}
	var s struct {
		tmp
		ID any `json:"id"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	r.Name, r.ID = s.Name, fmt.Sprint(s.ID)
	return nil
}

type Volume struct {
	ID   string
	Size int
}

func (r *Volume) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Size int `json:"size"`
	}
	var s struct {
		tmp
		ID any `json:"id"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	r.Size, r.ID = s.Size, fmt.Sprint(s.ID)
	return nil
}

func main() {
	var a Server
	var v Volume
	fmt.Println(json.Unmarshal([]byte(`{"id":1,"name":"web"}`), &a), a.ID, a.Name)
	fmt.Println(json.Unmarshal([]byte(`{"id":2,"size":40}`), &v), v.ID, v.Size)
}
