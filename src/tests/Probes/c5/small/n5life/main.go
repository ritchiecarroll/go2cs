package main

import (
	"bytes"
	"container/heap"
	"fmt"
	"math"
	"math/bits"
	"os"
	"strings"
	"text/template"
)

const W, H = 12, 6

type Board [H][W]bool

func (b Board) Next() (n Board) {
	defer func() {
		alive := 0
		for _, row := range n {
			for _, c := range row {
				if c {
					alive++
				}
			}
		}
		fmt.Println("alive", alive)
	}()
	var next Board
	for y := range b {
		for x := range b[y] {
			c := 0
			for _, d := range [...][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
				if b[(y+d[1]+H)%H][(x+d[0]+W)%W] {
					c++
				}
			}
			next[y][x] = c == 3 || c == 2 && b[y][x]
		}
	}
	return next
}

func (b *Board) String() string {
	var sb strings.Builder
	for _, row := range b {
		for _, c := range row {
			sb.WriteByte(map[bool]byte{true: '#', false: '.'}[c])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

type Point struct{ X, Y int }

type pq []*state
type state struct {
	Point
	cost, index int
}

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i]; q[i].index, q[j].index = i, j }
func (q *pq) Push(x any)        { s := x.(*state); s.index = len(*q); *q = append(*q, s) }
func (q *pq) Pop() (x any)      { old := *q; x = old[len(old)-1]; *q = old[:len(old)-1]; return }

func shortest(grid []string, from, to Point) (cost int, path []Point) {
	dist := map[Point]int{from: 0}
	prev := map[Point]Point{}
	q := &pq{{Point: from}}
	for q.Len() > 0 {
		s := heap.Pop(q).(*state)
		if s.Point == to {
			for p := to; p != from; p = prev[p] {
				path = append(path, p)
			}
			return s.cost, append(path, from)
		}
		for _, d := range []Point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
			p := Point{s.X + d.X, s.Y + d.Y}
			if p.Y < 0 || p.X < 0 || p.Y >= len(grid) || p.X >= len(grid[p.Y]) || grid[p.Y][p.X] == '#' {
				continue
			}
			c := s.cost + int(grid[p.Y][p.X]-'0')
			if old, ok := dist[p]; !ok || c < old {
				dist[p], prev[p] = c, s.Point
				heap.Push(q, &state{Point: p, cost: c})
			}
		}
	}
	return -1, nil
}

var tmpl = template.Must(template.New("r").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(
	`{{range $i, $p := .Path}}{{if $i}} <- {{end}}{{$p.X}},{{$p.Y}}{{end}}{{with .Name}} {{up .}}{{end}} {{printf "%05.2f" .Avg}}
`))

func main() {
	var b Board
	for _, p := range []Point{{1, 0}, {2, 1}, {0, 2}, {1, 2}, {2, 2}} {
		b[p.Y][p.X] = true
	}
	first := b
	for range 3 {
		b = b.Next()
	}
	fmt.Print(&b)
	fmt.Println(first == b, first[0][1], b[0])
	c, path := shortest([]string{"1191", "1#91", "1111"}, Point{0, 0}, Point{3, 0})
	fmt.Println(c, len(path))
	var buf bytes.Buffer
	err := tmpl.Execute(&buf, struct {
		Path []Point
		Name string
		Avg  float64
	}{path, "done", float64(c) / float64(len(path))})
	os.Stdout.Write(buf.Bytes())
	fmt.Println(err, bits.OnesCount64(math.Float64bits(1.5)), math.Hypot(3, 4), math.Inf(-1), -0.0, 1e21, float32(0.1))
}
