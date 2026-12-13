// Package widgets is named for the first label of its own module's host (widgets.org), like gonum's
// gonum.org/v1/gonum/blas/gonum: the converted namespace declares go.widgets.
package widgets

type Widget struct{ N int }

func (w Widget) Double() int { return w.N * 2 }

func Count(ws ...Widget) int { return len(ws) }
