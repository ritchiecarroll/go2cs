package lib

type other struct {
	Pos struct{ Line, Col int }
	Src interface{ Read() string }
}

func Other() other { return other{Pos: struct{ Line, Col int }{3, 4}} }

func (o other) Where() struct{ Line, Col int } { return o.Pos }

type Getter interface{ Get() *impl }

type getter struct{}

func (getter) Get() *impl { return New() }

var G Getter = getter{}

var Others = []other{Other()}

var ByName = map[string]*impl{"n": New()}

// Join moves the unnamed type between the two structs, as go-openapi/spec does.
func Join(i *impl, o other) (other, *impl) {
	o.Pos = i.Pos
	o.Src = i.Src
	n := New()
	n.Pos = o.Where()
	return o, n
}

type text string

func (t text) Read() string { return string(t) }

func Fill(i *impl, s string) { i.Src = text(s) }
