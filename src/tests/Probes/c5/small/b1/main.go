package main

import "fmt"

type alias1 struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	N int
}

type alias2 struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	S string
}

func fill1(in []map[string][]string) alias1 {
	raw := alias1{}
	raw.Security = make([]map[string]struct {
		List []string
		Pad  bool
	}, 0, len(in))
	for _, r := range in {
		v := make(map[string]struct {
			List []string
			Pad  bool
		}, len(r))
		for k, val := range r {
			v[k] = struct {
				List []string
				Pad  bool
			}{List: val}
		}
		raw.Security = append(raw.Security, v)
	}
	return raw
}

func fill2(in []map[string][]string) alias2 {
	raw := alias2{}
	raw.Security = make([]map[string]struct {
		List []string
		Pad  bool
	}, 0, len(in))
	for _, r := range in {
		v := make(map[string]struct {
			List []string
			Pad  bool
		}, len(r))
		for k, val := range r {
			v[k] = struct {
				List []string
				Pad  bool
			}{List: val}
		}
		raw.Security = append(raw.Security, v)
	}
	return raw
}

func main() {
	in := []map[string][]string{{"a": {"x", "y"}}}
	fmt.Println(fill1(in), fill2(in))
}
