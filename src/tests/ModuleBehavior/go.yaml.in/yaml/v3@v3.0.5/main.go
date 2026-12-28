// The sample program for go.yaml.in/yaml/v3 v3.0.5: a struct both ways, an error with its line, and a comment that stays.
package main

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

type server struct {
	Name  string            `yaml:"name"`
	Ports []int             `yaml:"ports,flow"`
	Env   map[string]string `yaml:"env,omitempty"`
}

func main() {
	var s server
	err := yaml.Unmarshal([]byte("name: web\nports: [80, 443]\nenv:\n  MODE: test\n"), &s)
	fmt.Println(s.Name, s.Ports, s.Env["MODE"], err)
	out, err := yaml.Marshal(s)
	fmt.Print(string(out), err, "\n")
	fmt.Println(yaml.Unmarshal([]byte("name: web\nports: many\n"), &s))

	var doc yaml.Node
	err = yaml.Unmarshal([]byte("# kept\na: 1 # one\nb: &x [2]\nc: *x\n"), &doc)
	doc.Content[0].Content[1].Value = "7"
	out, _ = yaml.Marshal(&doc)
	fmt.Print(string(out), err, "\n")
}
