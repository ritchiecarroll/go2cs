package lib

type Two struct {
	In  struct{ X int }
	Out struct{ Y string }
}

type One struct{ In struct{ X int } }

func Make() Two {
	t := Two{}
	t.In.X, t.Out.Y = 1, "lib"
	return t
}

func Take(v struct {
	In  struct{ X int }
	Out struct{ Y string }
}) int {
	return v.In.X + len(v.Out.Y)
}
