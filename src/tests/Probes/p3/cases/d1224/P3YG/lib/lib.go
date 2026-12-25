package lib

type One struct{ In struct{ X int } }

type Deep struct {
	A struct {
		B struct{ Z int }
	}
}

type Tag struct {
	Name string
	In   struct{ S string }
}

func Get() One {
	o := One{}
	o.In.X = 4
	return o
}

func GetDeep() Deep {
	d := Deep{}
	d.A.B.Z = 6
	return d
}

func Show(o One) int { return o.In.X * 10 }

func ShowDeep(d Deep) int { return d.A.B.Z * 10 }

func ShowTag(t Tag) string { return t.Name + ":" + t.In.S }
