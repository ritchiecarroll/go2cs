// Hidden types that no exported alias names in a position the walk follows.
package lib

import "strconv"

type plain struct{ n int }

func (p *plain) Set(s string) { p.n, _ = strconv.Atoi(s) }
func (p plain) Show() string  { return "plain " + strconv.Itoa(p.n) }

func NewPlain(n int) *plain { return &plain{n} }

type under struct{ n int }

func (u *under) Set(s string) { u.n, _ = strconv.Atoi(s) }
func (u under) Show() string  { return "under " + strconv.Itoa(u.n) }

type inner = under

type Cell[T any] struct{ V T }

type Pair = Cell[inner]

func NewPair(n int) Pair { return Pair{under{n}} }

type field struct{ n int }

func (f *field) Set(s string) { f.n, _ = strconv.Atoi(s) }
func (f field) Show() string  { return "field " + strconv.Itoa(f.n) }

type Rec = struct{ F field }

func NewRec(n int) Rec { return Rec{field{n}} }

type result struct{ n int }

func (r *result) Set(s string) { r.n, _ = strconv.Atoi(s) }
func (r result) Show() string  { return "result " + strconv.Itoa(r.n) }

type Make = func(int) *result

var Maker Make = func(n int) *result { return &result{n} }
