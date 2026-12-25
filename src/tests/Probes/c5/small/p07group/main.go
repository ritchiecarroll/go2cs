package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type LogLevel int

const (
	Debug LogLevel = iota
	Info
	Warn
	Error
)

var levels = map[string]LogLevel{"DEBUG": Debug, "INFO": Info, "WARN": Warn, "ERROR": Error}

func (l LogLevel) String() string {
	for k, v := range levels {
		if v == l {
			return k
		}
	}
	return "?" + strconv.Itoa(int(l))
}

type Entry struct {
	When  time.Time
	Level LogLevel
	Msg   string
	Attrs map[string]string
}
type Bucket struct {
	Count   int
	First   *Entry
	Samples [2]string
	PerHour [24]int
	Users   map[string]struct{}
	Lat     []time.Duration
}
type Report struct {
	ByLevel map[LogLevel]*Bucket
	ByUser  map[string]map[LogLevel]int
	Pairs   map[[2]string][]int
	Errs    []error
}

const logs = `2024-01-02T10:00:00Z INFO start user=ann lat=12ms
2024-01-02T10:05:00Z WARN slow query user=bob lat=1.5s
2024-01-02T11:00:00Z ERROR failed user=ann lat=3ms code=500
bad line
2024-01-02T11:30:00Z INFO done user=bob lat=250us
2024-13-02T11:30:00Z INFO done user=bob
2024-01-02T23:59:59Z NOPE x`

func parseLine(n int, line string) (*Entry, error) {
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return nil, fmt.Errorf("line %d: too short (%d)", n, len(parts))
	}
	when, err := time.Parse(time.RFC3339, parts[0])
	if err != nil {
		return nil, fmt.Errorf("line %d: %w", n, err)
	}
	lvl, ok := levels[parts[1]]
	if !ok {
		return nil, fmt.Errorf("line %d: level %q", n, parts[1])
	}
	e := &Entry{When: when, Level: lvl, Attrs: map[string]string{}}
	var words []string
	for _, p := range parts[2:] {
		if k, v, ok := strings.Cut(p, "="); ok {
			e.Attrs[k] = v
		} else {
			words = append(words, p)
		}
	}
	e.Msg = strings.Join(words, " ")
	return e, nil
}

func (r *Report) add(e *Entry) {
	b, ok := r.ByLevel[e.Level]
	if !ok {
		b = &Bucket{First: e, Users: map[string]struct{}{}}
		r.ByLevel[e.Level] = b
	}
	if b.Count < len(b.Samples) {
		b.Samples[b.Count] = e.Msg
	}
	b.Count++
	b.PerHour[e.When.Hour()]++
	r.ByLevel[e.Level].PerHour[0] += 2
	if u := e.Attrs["user"]; u != "" {
		b.Users[u] = struct{}{}
		if r.ByUser[u] == nil {
			r.ByUser[u] = map[LogLevel]int{}
		}
		r.ByUser[u][e.Level]++
		key := [2]string{u, e.Msg}
		r.Pairs[key] = append(r.Pairs[key], e.When.Minute())
		r.Pairs[key][0]++
	}
	if d, err := time.ParseDuration(e.Attrs["lat"]); err == nil {
		b.Lat = append(b.Lat, d)
	} else {
		r.Errs = append(r.Errs, err)
	}
}

func main() {
	r := Report{ByLevel: map[LogLevel]*Bucket{}, ByUser: map[string]map[LogLevel]int{}, Pairs: map[[2]string][]int{}}
	sc := bufio.NewScanner(strings.NewReader(logs))
	for n := 1; sc.Scan(); n++ {
		e, err := parseLine(n, sc.Text())
		if err != nil {
			r.Errs = append(r.Errs, err)
			continue
		}
		r.add(e)
	}
	for _, l := range slices.Sorted(maps.Keys(r.ByLevel)) {
		b := r.ByLevel[l]
		var tot time.Duration
		for _, d := range b.Lat {
			tot += d
		}
		fmt.Printf("%-5v %d %q %v %s avg=%v hrs=%v\n", l, b.Count, b.Samples, b.First.When.Format(time.TimeOnly), strings.Join(slices.Sorted(maps.Keys(b.Users)), "+"), tot/time.Duration(len(b.Lat)), b.PerHour[10:12])
	}
	for _, u := range []string{"ann", "bob", "cat"} {
		fmt.Println(u, r.ByUser[u], r.ByUser[u][Info], len(r.ByUser[u]))
	}
	fmt.Println(r.Pairs)
	for i, e := range r.Errs {
		fmt.Println(i, e)
	}

	words := strings.Fields("tea eat tan ate nat bat")
	groups := map[string][]string{}
	for _, w := range words {
		k := []byte(w)
		slices.Sort(k)
		groups[string(k)] = append(groups[string(k)], w)
	}
	var out [][]string
	for _, g := range groups {
		sort.Strings(g)
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) || len(out[i]) == len(out[j]) && out[i][0] < out[j][0] })
	fmt.Println(out, len(groups))
	idx := map[byte]map[int][]string{}
	for _, w := range words {
		if idx[w[0]] == nil {
			idx[w[0]] = map[int][]string{}
		}
		idx[w[0]][len(w)] = append(idx[w[0]][len(w)], w)
	}
	fmt.Println(idx, idx['t'][3][1], len(idx['z'][1]))
	grades := map[string][]float64{"al": {90, 85.5}, "bo": {70}}
	grades["bo"][0] += 5
	grades["al"][1]--
	avgs := make(map[string]float64, len(grades))
	for n, gs := range grades {
		for _, g := range gs {
			avgs[n] += g / float64(len(gs))
		}
	}
	fmt.Println(avgs)
	type stat struct{ min, max, n int }
	st := map[string]stat{}
	for i, w := range words {
		s, ok := st[w[1:]]
		if !ok {
			s = stat{min: i, max: i}
		}
		s.min, s.max, s.n = min(s.min, i), max(s.max, i), s.n+1
		st[w[1:]] = s
	}
	fmt.Printf("%+v\n", st)
	memo := map[int]int{}
	var fib func(int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		if v, ok := memo[n]; ok {
			return v
		}
		memo[n] = fib(n-1) + fib(n-2)
		return memo[n]
	}
	fmt.Println(fib(80), len(memo))
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for i := range 3 {
		fmt.Fprintf(w, "%*d|%-*s|", i+2, i, 4, strconv.Itoa(i*i))
	}
	fmt.Fprintln(w)
	bits := map[string]uint8{}
	bits["a"] |= 1 << 3
	bits["a"] ^= 0xFF
	bits["b"]--
	bits["c"] = bits["a"] >> 1 & 0x3
	fmt.Fprintln(w, bits)
}
