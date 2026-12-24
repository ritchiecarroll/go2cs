// Package lib holds a server type that another package embeds.
package lib

// Far is embedded by value and by pointer.
type Far struct{ Calls int }

// Grid takes a pointer to an array and fills another.
func (f *Far) Grid(args *[2][3]int, reply *[2]int) error {
	f.Calls++
	for i, row := range args {
		for _, v := range row {
			reply[i] += v
		}
	}
	return nil
}
