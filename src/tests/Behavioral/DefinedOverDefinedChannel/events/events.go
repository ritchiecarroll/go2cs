// Package events declares channel types of its own.
package events

// Names is a two-way channel.
type Names chan string

// Pairs has an array element, whose length the channel carries.
type Pairs chan [2]int

// Done is a receive-only channel.
type Done <-chan struct{}
