package lib

// Common and Value give their methods to the unnamed structs that embed them.
type Common struct{ Type string }

func (c *Common) Kind() string    { return c.Type }
func (c *Common) Rename(s string) { c.Type = s }
func (c *Common) String() string  { return "<" + c.Type + ">" }

type Value struct{ N int }

func (v Value) Num() int      { return v.N }
func (v Value) Error() string { return "value error" }

type Doc struct {
	Part *struct {
		Common
		Year string
	}
	Val struct {
		Value
		S string
	}
	List []*struct {
		*Common
		Deep *struct {
			Common
			Size int
		}
	}
}

func New() *Doc {
	d := &Doc{Part: &struct {
		Common
		Year string
	}{Common{"part"}, "y"}}
	d.Val.N = 7
	d.List = append(d.List, &struct {
		*Common
		Deep *struct {
			Common
			Size int
		}
	}{Common: &Common{"listed"}, Deep: &struct {
		Common
		Size int
	}{Common{"deep"}, 3}})
	return d
}

// Part returns this package's own conversion of the pointer.
func Part(d *Doc) any { return d.Part }
