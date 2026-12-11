package main

import "fmt"

type Job struct{ id int }

type Box[T any] struct{ v T }

type Two[A, B any] struct {
	a A
	b B
}

// Each alias's target holds a send-only or receive-only channel below a slice, an array, a generic type's
// arguments or a map: the `global using` written for it must keep the channel's direction and parse.
type Senders = []chan<- Job
type Receivers = []<-chan Job
type Pair = [2]chan<- Job
type Outbox = Box[chan<- Job]
type Duo = Two[chan<- Job, <-chan Job]
type Outboxes = map[string]Box[chan<- Job]
type Inboxes = map[string][]<-chan Job

func fill(s Senders, n int) {
	for i, c := range s {
		c <- Job{n + i}
	}
}

func main() {
	chans := []chan Job{make(chan Job, 1), make(chan Job, 1)}

	var s Senders
	var r Receivers

	for _, c := range chans {
		s = append(s, c)
		r = append(r, c)
	}

	fill(s, 10)

	for _, c := range r {
		fmt.Println("receivers:", (<-c).id)
	}

	p := Pair{chans[0], chans[1]}
	p[0] <- Job{20}
	p[1] <- Job{21}
	fmt.Println("pair:", (<-chans[0]).id, (<-chans[1]).id)

	out := Outbox{v: chans[0]}
	out.v <- Job{30}
	fmt.Println("outbox:", (<-chans[0]).id)

	d := Duo{a: chans[0], b: chans[1]}
	d.a <- Job{40}
	chans[1] <- Job{41}
	fmt.Println("duo:", (<-chans[0]).id, (<-d.b).id)

	boxes := Outboxes{"a": {v: chans[1]}}
	boxes["a"].v <- Job{50}
	fmt.Println("outboxes:", (<-chans[1]).id, len(boxes))

	in := Inboxes{"r": r}
	chans[0] <- Job{60}
	fmt.Println("inboxes:", (<-in["r"][0]).id, len(in["r"]))
}
