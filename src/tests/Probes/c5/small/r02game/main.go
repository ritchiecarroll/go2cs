package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

type Vec2 struct{ X, Y float64 }

func (a Vec2) Add(b Vec2) Vec2      { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Scale(k float64) Vec2 { return Vec2{X: a.X * k, Y: a.Y * k} }
func (a *Vec2) Move(d Vec2)         { a.X += d.X; a.Y += d.Y }
func (a Vec2) Len() float64         { return math.Hypot(a.X, a.Y) }

type Entity interface {
	Update(dt float64) (alive bool)
	Pos() Vec2
}
type Body struct {
	pos, vel Vec2
	hp       int
}

func (b *Body) Pos() Vec2 { return b.pos }

type Player struct {
	Body
	name  string
	bag   map[string]int
	stats struct {
		kills, deaths int
		best          [3]float64
	}
	onHit []func(p *Player, dmg int) int
}
type Bullet struct {
	*Body
	ttl float64
}

func (p *Player) Update(dt float64) bool {
	p.pos.Move(p.vel.Scale(dt))
	p.Body.vel = p.vel.Scale(0.5)
	return p.hp > 0
}
func (b *Bullet) Update(dt float64) bool {
	b.pos = b.pos.Add(b.vel.Scale(dt))
	b.ttl -= dt
	return b.ttl > 1e-9
}
func (p *Player) Hit(dmg int) *Player {
	for _, f := range p.onHit {
		dmg = f(p, dmg)
	}
	if p.hp -= dmg; p.hp <= 0 {
		p.hp = 0
		p.stats.deaths++
	}
	return p
}

type World struct {
	ents []Entity
	tick int
	size struct{ W, H int }
	tile [][]Tile
	log  strings.Builder
}
type Tile uint8

const (
	Grass Tile = iota
	Water
	Rock
	numTiles
)

var glyph = [numTiles]byte{Grass: '.', Water: '~', Rock: '#'}
var cost = map[Tile]int{Grass: 1, Water: 3}

func NewWorld(w, h int, rng *rand.Rand) *World {
	wd := &World{tile: make([][]Tile, h)}
	wd.size.W, wd.size.H = w, h
	for y := range wd.tile {
		wd.tile[y] = make([]Tile, w)
		for x := range wd.tile[y] {
			if r := rng.Float64(); r < .2 {
				wd.tile[y][x] = Rock
			} else if r < .35 {
				wd.tile[y][x] = Water
			}
		}
	}
	wd.tile[0][0], wd.tile[h-1][w-1] = Grass, Grass
	return wd
}
func (w *World) String() string {
	var sb strings.Builder
	for _, row := range w.tile {
		for _, t := range row {
			sb.WriteByte(glyph[t])
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

type P struct{ X, Y int }

func (w *World) Path(from, to P) (path []P, total int, ok bool) {
	dist := map[P]int{from: 0}
	prev := map[P]P{}
	open := []P{from}
	for len(open) > 0 {
		sort.Slice(open, func(i, j int) bool {
			a, b := open[i], open[j]
			if dist[a] != dist[b] {
				return dist[a] < dist[b]
			}
			return a.Y < b.Y || a.Y == b.Y && a.X < b.X
		})
		cur := open[0]
		open = open[1:]
		if cur == to {
			for p := to; p != from; p = prev[p] {
				path = append([]P{p}, path...)
			}
			return path, dist[to], true
		}
		for _, d := range [...]P{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			n := P{cur.X + d.X, cur.Y + d.Y}
			if n.X < 0 || n.Y < 0 || n.X >= w.size.W || n.Y >= w.size.H {
				continue
			}
			c, walk := cost[w.tile[n.Y][n.X]]
			if !walk {
				continue
			}
			nd := dist[cur] + c
			if old, seen := dist[n]; !seen || nd < old {
				dist[n], prev[n] = nd, cur
				if !seen {
					open = append(open, n)
				}
			}
		}
	}
	return
}
func (w *World) Step(dt float64) {
	w.tick++
	alive := w.ents[:0]
	for _, e := range w.ents {
		if e.Update(dt) {
			alive = append(alive, e)
		} else {
			fmt.Fprintf(&w.log, "t%d %T gone at %.2f; ", w.tick, e, e.Pos())
		}
	}
	w.ents = alive
}

func main() {
	rng := rand.New(rand.NewSource(7))
	w := NewWorld(12, 6, rng)
	fmt.Print(w)
	path, total, ok := w.Path(P{0, 0}, P{11, 5})
	fmt.Println(len(path), total, ok, path)
	p := &Player{Body: Body{hp: 10, vel: Vec2{4, 0}}, name: "zed", bag: map[string]int{"potion": 2}}
	p.onHit = append(p.onHit, func(p *Player, d int) int { return d - p.bag["armor"] }, func(_ *Player, d int) int { return max(d, 0) })
	b := &Bullet{&Body{pos: Vec2{1, 1}, vel: Vec2{0, -2}}, 0.3}
	w.ents = append(w.ents, p, b, Entity(&Bullet{Body: &Body{}, ttl: 0.1}))
	for range 4 {
		w.Step(0.1)
	}
	fmt.Println(w.log.String(), len(w.ents), p.pos, p.vel, b.pos.Len())
	p.bag["armor"] += 3
	p.Hit(5).Hit(1).Hit(4)
	p.bag["potion"]--
	p.stats.best[1] = math.Max(p.stats.best[1], 7.5)
	p.stats.kills += 2
	fmt.Println(p.hp, p.stats, p.bag, p.stats.best[1]/3)
	p.Hit(100)
	fmt.Println(p.hp, p.stats.deaths, p.Update(1))
	copyP := *p
	copyP.bag["shared"]++
	copyP.pos.X = 99
	copyP.stats.best[0] = -1
	fmt.Println(p.bag, p.pos.X != 99, p.stats.best[0], copyP.stats.best)
	dice := map[int]int{}
	for i := 0; i < 1000; i++ {
		dice[rng.Intn(6)+rng.Intn(6)+2]++
	}
	keys := []int{}
	for k := range dice {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		fmt.Printf("%2d %s\n", k, strings.Repeat("*", dice[k]/10))
	}
	deck := make([]string, 0, 52)
	for _, s := range "♠♥♦♣" {
		for _, r := range strings.Split("A 2 3 10 K", " ") {
			deck = append(deck, r+string(s))
		}
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	hands := [2][]string{}
	for i, c := range deck[:10] {
		hands[i%2] = append(hands[i%2], c)
	}
	fmt.Println(hands, len(deck), cap(deck))
	fmt.Println(math.Round(math.Atan2(1, 1)*180/math.Pi), math.Floor(-1.5), rng.NormFloat64() < 10, math.Trunc(1e3/7))
}
