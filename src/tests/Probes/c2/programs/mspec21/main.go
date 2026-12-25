package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/go-openapi/spec"
)

func main() {
	var s spec.Swagger
	fmt.Println(json.Unmarshal([]byte(`{"swagger":"2.0","info":{"title":"t","version":"1"},"security":[{"k":["a"]},{"e":[]}],"paths":{}}`), &s))
	var b bytes.Buffer
	fmt.Println(gob.NewEncoder(&b).Encode(s.SwaggerProps))
	var p spec.SwaggerProps
	fmt.Println(gob.NewDecoder(&b).Decode(&p), p.Security, p.Info.Title)
	j, err := json.Marshal(s)
	fmt.Println(string(j), err)
}
