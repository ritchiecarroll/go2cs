package main

import (
	"fmt"
	"sort"

	"github.com/hashicorp/go-version"
)

func main() {
	var vs version.Collection
	for _, s := range []string{"1.2.3", "v1.10.0-beta1", "1.10", "0.9.0+ent", "bad"} {
		v, err := version.NewVersion(s)
		if err != nil {
			fmt.Println(err)
			continue
		}
		vs = append(vs, v)
	}
	sort.Sort(vs)
	for _, v := range vs {
		seg := v.Segments()
		seg[0] = 99
		fmt.Println(v, v.Original(), v.Segments(), v.Segments64()[1], v.Prerelease(), v.Metadata(), v.Core())
	}
	cs, err := version.NewConstraint("~> 1.2, != 1.10")
	fmt.Println(cs, err, len(cs))
	for _, v := range vs {
		fmt.Println(v, cs.Check(v), v.Compare(vs[1]), v.LessThan(vs[2]))
	}
	m := map[string]*version.Version{"a": version.Must(version.NewSemver("3.0.0"))}
	b, _ := m["a"].MarshalText()
	fmt.Println(string(b), m["a"].Equal(version.Must(version.NewVersion("3"))))
}
