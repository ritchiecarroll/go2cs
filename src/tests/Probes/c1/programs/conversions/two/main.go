package main

import "fmt"

type aAlias struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	N int
}

type bAlias struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	Empty bool
}

func enc(n string) bAlias {
	var raw bAlias
	raw.Security = make([]map[string]struct {
		List []string
		Pad  bool
	}, 0, 1)
	v := make(map[string]struct {
		List []string
		Pad  bool
	}, 1)
	v[n] = struct {
		List []string
		Pad  bool
	}{List: []string{n}}
	raw.Security = append(raw.Security, v)
	return raw
}

func enca(n string) aAlias {
	var raw aAlias
	raw.Security = make([]map[string]struct {
		List []string
		Pad  bool
	}, 0, 1)
	v := make(map[string]struct {
		List []string
		Pad  bool
	}, 1)
	v[n] = struct {
		List []string
		Pad  bool
	}{List: []string{n}}
	raw.Security = append(raw.Security, v)
	return raw
}

func main() {
	b := enc("x")
	a := aAlias{Security: b.Security}
	b.Security = enca("y").Security
	for _, req := range a.Security {
		for k, val := range req {
			fmt.Println(k, val.List, val.Pad)
		}
	}
	fmt.Printf("%v %+v\n", a, b)
}
