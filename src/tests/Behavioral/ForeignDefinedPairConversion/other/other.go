package other

type Key struct {
	Code int
	Text string
}

type Event Key

func (e Event) String() string { return "event " + e.Text }
