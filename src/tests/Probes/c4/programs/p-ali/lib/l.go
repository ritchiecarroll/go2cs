package lib

type Meta struct {
	Name string `json:"name"`
	Kind int
}

func (m Meta) Title() string    { return "t " + m.Name }
func (m *Meta) Rename(s string) { m.Name = s }

type Alias = Meta
