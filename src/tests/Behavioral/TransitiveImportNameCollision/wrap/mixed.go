package wrap

import (
	"fmt"

	"TransitiveImportNameCollision/conn"
)

// mixed promotes methods whose one signature names a type of each package called stats, and this file imports neither.
type mixed struct {
	conn.Mixer
	n int
}

func (m *mixed) Close() string { m.n++; return "mixed" }

// Mixed calls each promoted method, directly and through the interface.
func Mixed() {
	m := &mixed{Mixer: conn.NewMixer()}
	var i conn.Mixer = m
	r := m.Mix(conn.New().Handler())
	fmt.Println("mixed:", r.Count(), i.Back(r).Tag(), m.Back(conn.New().Recorder()).Tag(), i.Close(), m.n)
}
