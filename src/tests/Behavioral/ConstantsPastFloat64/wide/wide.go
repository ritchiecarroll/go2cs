// Package wide declares constants that no float64 holds, for another package.
package wide

// Big and Third are past float64, and Third is not whole.
const (
	Big   = 1e1301
	Third = Big / 3
)
