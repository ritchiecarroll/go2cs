package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/Masterminds/semver/v3"
)

type pkg struct {
	Name    string
	Version *semver.Version
	Needs   *semver.Constraints
}

func main() {
	var vs []*semver.Version
	for _, s := range []string{"1.2.3", "v1.10", "1.0.0-beta.2+build5", "1.0.0", "0.4"} {
		v, err := semver.NewVersion(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
		vs = append(vs, v)
	}
	sort.Sort(semver.Collection(vs))
	for _, v := range vs {
		fmt.Println(v, v.Original(), v.Major(), v.Minor(), v.Patch(), v.Prerelease(), v.Metadata())
	}
	_, err := semver.StrictNewVersion("1.2")
	fmt.Println(err, errors.Is(err, semver.ErrInvalidSemVer))
	c, err := semver.NewConstraint(">= 1.2, < 2 || ~0.4")
	fmt.Println(c, err)
	for _, v := range vs {
		ok, why := c.Validate(v)
		fmt.Println(v, ok, why)
	}
	n := vs[0].IncMajor()
	m, _ := vs[1].SetPrerelease("rc.1")
	fmt.Println(n.String(), m, vs[1], n.GreaterThan(vs[0]), vs[1].Equal(vs[1]))
	var p pkg
	err = json.Unmarshal([]byte(`{"Name":"x","Version":"2.1.0","Needs":"^2.0"}`), &p)
	b, _ := json.Marshal(p)
	fmt.Println(err, string(b), p.Needs.Check(p.Version))
}
