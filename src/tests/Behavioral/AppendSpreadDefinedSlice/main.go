package main

import "fmt"

type Rows []struct{ F int }

type Ptrs []*struct{ G string }

type Deep []struct {
	In struct{ V int }
	L  []struct{ W string }
}

type Point struct{ F int }

type Points []Point

type table struct{ rows Rows }

func double(x Rows) Rows { return append(x, x...) }

func (t *table) add(more ...struct{ F int }) { t.rows = append(t.rows, more...) }

func sum(rows ...struct{ F int }) (n int) {
	for _, r := range rows {
		n += r.F
	}
	return n
}

func first[S ~[]E, E any](s S, more ...E) E {
	return append(s, more...)[0]
}

func main() {
	r := double(Rows{{1}, {2}})
	fmt.Println(r, len(r), r[3].F)
	r = append(r, struct{ F int }{9})
	r = append(r, r[0], r[1])
	r = append(r[:1], r[2:]...)
	fmt.Println(r, sum(r...), sum(r[1:3]...))

	// A copy has storage of its own, and a pointer in it does not.
	clone := append(Rows(nil), r...)
	clone[0].F = 50
	fmt.Println(clone[0].F, r[0].F)

	p := Ptrs{{"a"}}
	p = append(p, p...)
	p[1].G = "b"
	fmt.Println(p[0].G, len(p))

	d := Deep{{L: []struct{ W string }{{"w"}}}}
	d = append(d, d...)
	d[0].In.V = 5
	d[0].L[0].W = "z"
	fmt.Println(d)

	var t table
	t.add(r...)
	t.add(struct{ F int }{77})
	t.add(Point{78})
	t.rows = append(t.rows, t.rows...)
	fmt.Println(t.rows, len(t.rows))

	plain := []struct{ F int }{{8}}
	r = append(r, plain...)
	plain = append(plain, r...)
	fmt.Println(len(r), len(plain), plain[1].F)

	q := Points{{3}}
	q = append(q, q...)
	r = append(r, q[0], Point{4})
	fmt.Println(q, r[len(r)-1], r[len(r)-2])

	type local []struct{ Q int }
	l := local{{1}}
	l = append(l, l...)
	fmt.Println(l, first(l, l...), first(r, r...))

	defer func(rows ...struct{ F int }) { fmt.Println("deferred", len(rows)) }(r...)
	fmt.Printf("%T %T %v\n", r, l, any(r[0]) == any(struct{ F int }{1}))
}
