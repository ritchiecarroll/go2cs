package libs

type quiet interface {
	Loud() string
	Soft() string
}

type quietImpl struct{}

func (quietImpl) Loud() string { return "loud" }
func (quietImpl) Soft() string { return "soft" }

// Shown is another name of an unexported interface.
type Shown = quiet

type Shows struct{ Shown }

func NewShows() Shows { return Shows{quietImpl{}} }
