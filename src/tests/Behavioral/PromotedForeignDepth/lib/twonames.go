package lib

// Teller is reached through one field of Told, by each name that Told has.
type Teller interface {
	Tell() string
	Count() int
}

// Told embeds the interface.
type Told struct {
	Teller
	K int
}

// Retold is a type of its own over Told, with Told's fields.
type Retold Told

// Voice is a Teller.
type Voice struct {
	Text string
	N    int
}

func (v Voice) Tell() string { return "tell " + v.Text }

func (v Voice) Count() int { return v.N }
