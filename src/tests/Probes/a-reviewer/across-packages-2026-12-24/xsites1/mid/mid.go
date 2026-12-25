// Types that embed the first package's, and constants derived from its constants.
package mid

import "xsites1/lib"

type E struct {
	lib.T
	Extra int
}

type EP struct{ *lib.T }

type E2 struct{ E }

const Twice = lib.Ci * 2
const MSec = 2 * lib.Sec
const Greeting lib.Str = "hi"
const Flag = lib.Cb && true
const Word = lib.Cs + "w"
const Letter = lib.Cr + 1
