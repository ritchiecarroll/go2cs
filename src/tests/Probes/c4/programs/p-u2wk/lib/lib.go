package lib

type I interface{ m() string }
type T struct{ N int }

func (T) m() string { return "lib.m" }
func CallM(i I) string { return i.m() }

type Marker interface{ mark(); Name() string }
type Un struct{}

func (Un) mark()        {}
func (Un) Name() string { return "un" }
func UseMarker(m Marker) string { return m.Name() }
