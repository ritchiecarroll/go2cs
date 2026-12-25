package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"text/tabwriter"
	"time"
)

type Status int

const (
	Pending Status = iota + 1
	Running
	Done
)

func (s Status) MarshalText() ([]byte, error) { return []byte(strings.ToLower(s.String())), nil }
func (s *Status) UnmarshalText(b []byte) error {
	for _, x := range []Status{Pending, Running, Done} {
		if strings.EqualFold(x.String(), string(b)) {
			*s = x
			return nil
		}
	}
	return fmt.Errorf("bad status %q", b)
}
func (s Status) String() string { return [...]string{"?", "Pending", "Running", "Done"}[s] }

type Meta struct {
	Tags  []string        `json:"tags,omitempty"`
	Attrs map[string]*int `json:"attrs"`
	Extra json.RawMessage `json:"extra,omitempty"`
	Dur   time.Duration   `json:"dur"`
}

type Job struct {
	ID int `json:"id"`
	Meta
	Status Status    `json:"status"`
	Next   *Job      `json:"next,omitempty"`
	Hist   [2]Status `json:"hist"`
	secret string
}

type Pool struct {
	sync.WaitGroup
	mu   sync.Mutex
	done map[int]Job
	n    atomic.Int64
}

func (p *Pool) worker(ctx context.Context, id int, in <-chan Job, out chan<- Job) {
	defer p.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-in:
			if !ok {
				return
			}
			j.Hist[0], j.Status = j.Status, Running
			p.n.Add(int64(j.ID))
			j.Hist[1], j.Status = j.Status, Done
			j.secret = fmt.Sprint(id)
			out <- j
		}
	}
}

func main() {
	seven := 7
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	in, out := make(chan Job), make(chan Job, 3)
	p := &Pool{done: map[int]Job{}}
	for i := range 4 {
		p.Add(1)
		go p.worker(ctx, i, in, out)
	}
	go func() {
		defer close(in)
		for i := 1; i <= 20; i++ {
			in <- Job{ID: i, Status: Pending, Meta: Meta{Attrs: map[string]*int{"n": nil, "s": &seven}, Dur: time.Duration(i) * time.Millisecond}}
		}
	}()
	go func() { p.Wait(); close(out) }()
	for j := range out {
		p.mu.Lock()
		p.done[j.ID] = j
		p.mu.Unlock()
	}
	ids := make([]int, 0)
	for id := range p.done {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int { return b - a })
	fmt.Println(ids, p.n.Load(), len(p.done))
	j := p.done[3]
	j.Next = &Job{ID: 99, Status: Pending, Meta: Meta{Tags: []string{"<x>", "y"}, Extra: json.RawMessage(`{"k":[1,2]}`)}}
	b, err := json.MarshalIndent(j, "", "  ")
	fmt.Println(string(b), err)
	var back Job
	err = json.Unmarshal(b, &back)
	fmt.Println(back.Next.Tags, *back.Attrs["s"], back.Attrs["n"] == nil, back.Status, back.Hist, back.Dur, string(back.Next.Extra), err)
	err = json.Unmarshal([]byte(`{"id":"x"}`), &back)
	fmt.Println(err)
	err = json.Unmarshal([]byte(`{"status":"zzz"}`), &back)
	fmt.Println(err)
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	for _, id := range ids[:3] {
		fmt.Fprintf(tw, "%d\t%v\t%s\t\n", id, p.done[id].Status, p.done[id].Dur)
	}
	tw.Flush()
	var once sync.Once
	for range 3 {
		once.Do(func() { fmt.Println("once") })
	}
	ov := sync.OnceValue(func() int { fmt.Println("calc"); return 42 })
	fmt.Println(ov(), ov())
}
