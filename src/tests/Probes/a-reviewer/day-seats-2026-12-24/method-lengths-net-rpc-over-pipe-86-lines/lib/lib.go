// Package lib has a service type that another package embeds.
package lib

type Far struct{ Calls int }

func (f *Far) Turn(args [2][2]int, reply *[2][2]int) error {
	f.Calls++
	reply[0][0], reply[0][1], reply[1][0], reply[1][1] = args[1][0], args[0][0], args[1][1], args[0][1]
	return nil
}

func (f Far) Count(args [4]string, reply *int) error {
	for _, s := range args {
		*reply += len(s)
	}
	return nil
}
