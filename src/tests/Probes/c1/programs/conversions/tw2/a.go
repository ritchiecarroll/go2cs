package main

type aAlias struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	N int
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
