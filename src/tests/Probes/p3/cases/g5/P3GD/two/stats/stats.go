package stats

import "fmt"

type Gauge struct{ V int }

func (g Gauge) String() string { return fmt.Sprint("gauge ", g.V) }
func (g Gauge) Record() string { return fmt.Sprint("recorded ", g.V) }

type Recorder interface{ Record() string }

type Shared struct{ T int }
