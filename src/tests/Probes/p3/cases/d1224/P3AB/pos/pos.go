package pos

type Pos struct{ Line, Column int }

type Range struct{ Start, End Pos }

type Data struct {
	Cells [2]int
	Tags  []string
}

type Deep struct {
	Grid [2][2]int
	In   Data
	Arr  [2]Data
	M    map[string]int
	P    *int
	Pos
}
