// Package event is named for a C# keyword: its class is event_package, and a value adapter that qualifies one of
// its interfaces takes the prefix event_ (ImplementGenerator's AdapterInterfacePrefix reads the class name).
package event

type Recorder interface {
	Record() int
}

// Twice calls through the interface from the declaring package.
func Twice(r Recorder) int { return 2 * r.Record() }
