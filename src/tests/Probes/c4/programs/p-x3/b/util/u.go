package util

import au "x3/a/util"

const Name = "b" + au.Name
func F(i int) int { return au.F(i) * 2 }
type T struct{ au.T; W int }
