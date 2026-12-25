package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/openapi3gen"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

const spec = `
openapi: 3.0.0
info: {title: T, version: "1.0"}
servers: [{url: "http://h/v1"}]
paths:
  /pets/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: integer, minimum: 1}}
    get:
      parameters:
        - {name: tags, in: query, style: form, explode: false, schema: {type: array, maxItems: 2, items: {type: string}}}
        - {name: X-H, in: header, schema: {type: string, enum: [a, b]}}
      responses:
        "200":
          description: ok
          content: {application/json: {schema: {$ref: "#/components/schemas/Pet"}}}
    post:
      requestBody: {required: true, content: {application/json: {schema: {$ref: "#/components/schemas/Pet"}}}}
      responses: {"204": {description: none}}
components:
  schemas:
    Pet:
      type: object
      required: [name]
      additionalProperties: false
      properties:
        name: {type: string, minLength: 2, pattern: "^[a-z]+$"}
        age: {type: integer, maximum: 30, nullable: true}
        kind: {oneOf: [{type: string}, {type: number, multipleOf: 0.5}]}
        when: {type: string, format: date}
        self: {$ref: "#/components/schemas/Pet"}
`

type gen struct {
	ID   int             `json:"id"`
	Name string          `json:"name,omitempty"`
	M    map[string]*gen `json:"m"`
	L    []float32       `json:"l"`
}

func main() {
	cwd, _ := os.Getwd()
	l := openapi3.NewLoader()
	doc, err := l.LoadFromData([]byte(spec))
	fmt.Println(err, doc.Validate(l.Context), doc.Paths.Len())
	r, err := gorillamux.NewRouter(doc)
	fmt.Println(err)
	for _, c := range []struct{ m, u, h, b string }{{"GET", "/pets/5?tags=a,b", "a", ""}, {"GET", "/pets/0", "", ""}, {"GET", "/pets/x", "", ""}, {"GET", "/pets/5?tags=a,b,c", "z", ""}, {"POST", "/pets/1", "", `{"name":"rex","age":null,"kind":1.5,"when":"2026-12-24","self":{"name":"ab"}}`}, {"POST", "/pets/1", "", `{"name":"R","age":31,"kind":true,"x":1}`}, {"POST", "/pets/1", "", ``}, {"POST", "/pets/1", "", `{`}, {"PUT", "/pets/1", "", ""}, {"GET", "/none", "", ""}} {
		req := httptest.NewRequest(c.m, "http://h/v1"+c.u, strings.NewReader(c.b))
		if c.b != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if c.h != "" {
			req.Header.Set("X-H", c.h)
		}
		route, params, err := r.FindRoute(req)
		if err != nil {
			fmt.Println(c.m, c.u, "route:", err)
			continue
		}
		in := &openapi3filter.RequestValidationInput{Request: req, PathParams: params, Route: route, Options: &openapi3filter.Options{MultiError: true}}
		err = openapi3filter.ValidateRequest(context.Background(), in)
		fmt.Println(c.m, c.u, params, err)
		if c.m == "GET" && err == nil {
			for _, body := range []string{`{"name":"ok"}`, `{"age":1}`} {
				fmt.Println(openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{RequestValidationInput: in, Status: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}))
			}
		}
	}
	j, _ := doc.Components.Schemas["Pet"].Value.MarshalJSON()
	fmt.Println(string(j))
	ref, err := openapi3gen.NewSchemaRefForValue(&gen{}, openapi3.Schemas{})
	j, _ = ref.MarshalJSON()
	fmt.Println(string(j), err)
	_, err = l.LoadFromData([]byte("openapi: 3.0.0\npaths: {/x: {get: {responses: {200: {$ref: '#/nope'}}}}}"))
	fmt.Println(err)
	sch, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"$defs":{"n":{"type":"object","properties":{"v":{"type":"integer"},"next":{"$ref":"#/$defs/n"}},"required":["v"]}},"$ref":"#/$defs/n","if":{"properties":{"v":{"const":1}}},"then":{"required":["next"]},"unevaluatedProperties":false}`))
	c := jsonschema.NewCompiler()
	c.AddResource("s.json", sch)
	s, err2 := c.Compile("s.json")
	fmt.Println(err, err2)
	for _, d := range []string{`{"v":2}`, `{"v":1}`, `{"v":1,"next":{"v":"x"}}`, `{"v":2,"z":0}`, `[]`} {
		v, _ := jsonschema.UnmarshalJSON(strings.NewReader(d))
		err := s.Validate(v)
		var ve *jsonschema.ValidationError
		fmt.Println(d, errors.As(err, &ve))
		if ve != nil {
			fmt.Printf("%s %d\n", strings.ReplaceAll(ve.Error(), cwd, "CWD"), len(ve.Causes))
		}
	}
	var n yaml.Node
	yaml.Unmarshal([]byte("# head\na: &x [1, 2] # line\nb: *x\nc: |\n  t\n"), &n)
	n.Content[0].Content[1].Content[0].Value = "9"
	var buf bytes.Buffer
	e := yaml.NewEncoder(&buf)
	e.SetIndent(2)
	fmt.Println(e.Encode(&n), buf.String())
}
