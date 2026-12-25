package main

import "go2cs/P3O7/lib"

type rec struct {
	nil  int
	true bool
}

type recs []rec

type table map[string]rec

type byRec map[rec]int

type ptrs []*rec

type pair [2]rec

type same = rec

type again rec

type far = lib.Rec

type idx map[int]string

type five [5]int

type deep struct {
	rec
	in  rec
	all recs
}
