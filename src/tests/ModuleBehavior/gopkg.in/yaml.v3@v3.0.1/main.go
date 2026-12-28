// The sample program for gopkg.in/yaml.v3 v3.0.1: an anchor and a merge key, a struct written back, and an unknown field refused.
package main

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type job struct {
	Image string   `yaml:"image"`
	Steps []string `yaml:"steps"`
	Retry int      `yaml:"retry,omitempty"`
}

func main() {
	var jobs map[string]job
	err := yaml.Unmarshal([]byte("base: &b\n  image: go\n  retry: 2\ntest:\n  <<: *b\n  steps: [vet, test]\n"), &jobs)
	fmt.Println(jobs["test"].Image, jobs["test"].Steps, jobs["test"].Retry, err)
	out, err := yaml.Marshal(jobs)
	fmt.Print(string(out), err, "\n")
	d := yaml.NewDecoder(strings.NewReader("image: go\nstep: x\n"))
	d.KnownFields(true)
	var j job
	fmt.Println(d.Decode(&j))
}
