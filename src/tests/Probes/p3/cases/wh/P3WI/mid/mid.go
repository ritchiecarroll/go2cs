package mid

import "P3WI/lib"

var Last lib.Marked[lib.Tag, int]

func Keep(m lib.Marked[lib.Tag, int]) lib.TagInt {
	Last = m
	return Last
}

func Fill(s *lib.Store[string, lib.CM[string, int]]) {
	s.Put("mid", lib.CM[string, int]{"m": 7})
}
