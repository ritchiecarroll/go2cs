// Package lib hands its type parameter to util's generics; the program does not import util.
package lib

import (
	"fmt"

	"go2cs/P3V5/util"
)

type Keyed interface {
	comparable
	String() string
}

func Gather[S fmt.Stringer](s S) string {
	all := util.Collect(s, s)
	return fmt.Sprint(len(all), all[0].String(), all[2].String())
}

func Positions[K Keyed](ks ...K) int { return len(util.Index(ks...)) + len(ks[0].String()) }

func Shown[S fmt.Stringer](s S) string { return util.Describe(s) + " " + s.String() }

func Queued[S fmt.Stringer](s S) string { return util.Queue(s).String() }

func Own[S fmt.Stringer](s S) string {
	all := make([]S, 2)
	all[0] = s
	return fmt.Sprint(all[0].String(), all[1].String())
}
