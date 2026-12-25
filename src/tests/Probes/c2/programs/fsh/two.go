package main

type gobProps struct {
	Security []map[string]struct {
		List []string
		Pad  bool
	}
	Alias *int
}

func props(a gobAlias) gobProps {
	raw := gobProps{Security: a.Security}
	raw.Security = append(raw.Security, map[string]struct {
		List []string
		Pad  bool
	}{"z": {Pad: true}})
	return raw
}

type dst struct {
	To struct {
		P pt
		L lvl
	}
	From interface{ Pos() (pt, lvl) }
	In   struct{ N int }
}

type holder struct {
	Nest struct{ In struct{ N int } }
}

func use(v struct{ N int }) int { return v.N }
