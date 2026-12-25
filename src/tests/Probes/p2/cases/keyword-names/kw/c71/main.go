// Regression test: a struct VALUE-embedding an interface whose converted C# type name is
// Δ-renamed (shadow-marker collision rename). log/slog declares `type Handler interface`
// AND `func (l *Logger) Handler()` — the method/type name collision makes the converter
// rename the TYPE to ΔHandler, while the struct field embedding it keeps the markerless Go
// embed name (`public ΔHandler Handler;`). testing/slogtest's `type wrapper struct
// { slog.Handler; … }` then broke in BOTH generated wrapper forms: the ImplementGenerator
// derived the promoted-forwarder FIELD name from the interface TYPE name, emitting bare
// `ΔHandler.lock(…)` in the value partial struct (CS0103) and `m_box.Value.ΔHandler.…`
// in the pointer adapter (CS1061). The field name must be the Δ-stripped simple name.
package main

import "fmt"

type Logger struct {
	name string
}

// Method named Handler collides with the type name below — the converter Δ-renames the TYPE
// (ΔHandler) but keeps the markerless name for struct fields that embed it.
func (l Logger) Handler() string { return "logger:" + l.name }

type Handler interface {
	lock(level int) bool
	event(msg string) string
	checked(name string) string
}

type baseHandler struct {
	level int
}

func (b baseHandler) lock(level int) bool        { return level >= b.level }
func (b baseHandler) event(msg string) string    { return "base:" + msg }
func (b baseHandler) checked(name string) string { return "base-name:" + name }

// wrapper VALUE-embeds the Δ-renamed interface and overrides ONE method (Handle);
// Enabled/WithName promote through the embedded interface field in both wrapper forms.
type wrapper struct {
	Handler
	prefix string
}

func (w wrapper) event(msg string) string { return w.prefix + w.Handler.event(msg) }

func main() {
	l := Logger{name: "test"}
	fmt.Println(l.Handler())

	base := baseHandler{level: 2}

	// VALUE cast → partial-struct implementation (promoted members forward through the field).
	var hv Handler = wrapper{Handler: base, prefix: "wrap:"}
	fmt.Println(hv.lock(1), hv.lock(3))
	fmt.Println(hv.event("msg"))
	fmt.Println(hv.checked("n"))

	// POINTER cast → ж-adapter implementation (promoted members forward through m_box.Value).
	hp := &wrapper{Handler: base, prefix: "ptr:"}
	var hpi Handler = hp
	fmt.Println(hpi.lock(2))
	fmt.Println(hpi.event("msg"))
	fmt.Println(hpi.checked("p"))
}
