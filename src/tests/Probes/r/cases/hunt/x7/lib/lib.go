package lib

type Pos struct {
	Name       string
	Start, End struct{ Line, Col int }
}
