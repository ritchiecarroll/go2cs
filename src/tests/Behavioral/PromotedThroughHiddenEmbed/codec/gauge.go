package codec

// Gauge promotes the methods of an UNEXPORTED embedded pointer, and Dial of one that stands one struct deeper.
type Gauge struct{ *meter }

type Dial struct{ face }

type face struct{ *meter }

type meter struct{ n int }

func (m *meter) Turn(d int) int      { m.n += d; return m.n }
func (m *meter) Both() (int, string) { return m.n, "both" }
func (m *meter) Reset()              { m.n = 0 }
func (m *meter) Counter() func() int { return func() int { m.n++; return m.n } }
func (m meter) Read() int            { return m.n }

func NewGauge(n int) Gauge { return Gauge{&meter{n}} }
func NewDial(n int) Dial   { return Dial{face{&meter{n}}} }
