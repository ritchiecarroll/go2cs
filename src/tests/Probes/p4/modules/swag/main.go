package main

import (
	"fmt"
	"github.com/swaggo/swag"
)

type spec struct{}

func (spec) ReadDoc() string { return "{\"swagger\":\"2.0\"}" }

func main() {
	swag.Register("s", spec{})
	d, err := swag.ReadDoc("s")
	fmt.Println("RESULT", d, err)
	p := swag.New()
	fmt.Println("RESULT", p.GetSwagger().Swagger)
}
