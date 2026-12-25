package pub

import "P3PN1/cmd/tool/internal/x"

func Name() string { return "pub" }

func Sum(a, b int) int { return x.Double(a) + x.Double(b) }

type Tally struct{ acc x.Acc }

func (t *Tally) Add(d int) { t.acc.Add(d) }

func (t Tally) Total() int { return t.acc.N }
