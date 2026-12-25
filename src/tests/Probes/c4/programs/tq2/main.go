package main

import (
	"fmt"
	"io/fs"
	"example.com/tq2/lib"
)

var _ fmt.Stringer
var _ fs.FileInfo
var _ lib.X

type Al = lib.Info
type Ax = lib.X
type x struct{ fs.FileInfo }
type T0 struct {
	lib.Info
	FileInfo int
}
type T1 struct {
	lib.D
	lib.W
	*T0
}

func (T1) Name() string { return "own" }
type T2 struct {
	*lib.Y
	Al
	T1
}
type T3 struct {
	fs.FileInfo
	T0
	*Al
}
type T4 struct {
	fs.FileInfo
}
type T5 struct {
	*T0
	fmt.Stringer
}

func (T5) Name() string { return "own" }
type T6 struct {
	fs.FileInfo
}

func (T6) Name() string { return "own" }
type T7 struct {
	T6
	*T1
	*T4
	FileInfo int
}
type T8 struct {
	*T0
	T6
}
type T9 struct {
	fmt.Stringer
	T8
}
type T10 struct {
	Ax
	T4
	T0
}
type T11 struct {
	*T3
	T1
}
type T12 struct {
	*T5
	T6
	T0
}

func (T12) Name() string { return "own" }
type T13 struct {
	*T12
	*T4
}
type T14 struct {
	T2
	*T10
	T3
}
type T15 struct {
	T6
	T9
	T7
}
type T16 struct {
	T6
	*T9
}
type T17 struct {
	T15
	lib.Y
	*T14
}
type T18 struct {
	*T12
	FileInfo int
}
type T19 struct {
	T7
}
type T20 struct {
	*T15
}
type T21 struct {
	*T20
}
type T22 struct {
	*T14
	*T17
	FileInfo int
}
type T23 struct {
	Ax
}

func (T23) Name() string { return "own" }
type T24 struct {
	*lib.X
	FileInfo int
}
type T25 struct {
	x
	lib.W
}

func (T25) Name() string { return "own" }
type T26 struct {
	T18
}
type T27 struct {
	*T24
}

func (T27) Name() string { return "own" }
type T28 struct {
	lib.X
}
type T29 struct {
	*T23
	lib.S
	T18
}

func (T29) Name() string { return "own" }
type T30 struct {
	T24
	*T26
}

func (T30) Name() string { return "own" }
type T31 struct {
	*T26
	T27
}
type T32 struct {
	*Al
	*lib.Y
}
type T33 struct {
	*lib.X
}
type T34 struct {
	T26
}
type T35 struct {
	T26
	lib.D
	T27
}
type T36 struct {
	*T24
	*lib.X
}
type T37 struct {
	*lib.Info
	x
	lib.W
	FileInfo int
}

func (T37) Name() string { return "own" }
type T38 struct {
	*Al
	T29
	*T30
}
type T39 struct {
	*T31
}
type T40 struct {
	*Al
	T38
	*T37
}
type T41 struct {
	*T31
	T39
}
type T42 struct {
	lib.Info
}

func (T42) Name() string { return "own" }
type T43 struct {
	*T36
	*lib.Y
	Ax
	FileInfo int
}

func (T43) Name() string { return "own" }
type T44 struct {
	lib.Z
}
type T45 struct {
	T33
	T35
}
type T46 struct {
	*T41
	Al
	*T39
}
type T47 struct {
	T43
}
type T48 struct {
	T44
	fs.FileInfo
	lib.Z
}
type T49 struct {
	T41
}

func (T49) Name() string { return "own" }
type T50 struct {
	T39
	*T41
}
type T51 struct {
	*T41
}

func (T51) Name() string { return "own" }
type T52 struct {
	*T48
}

func (T52) Name() string { return "own" }
type T53 struct {
	*lib.Info
	T50
}
type T54 struct {
	T52
	lib.Y
	lib.X
}
type T55 struct {
	lib.Y
	*Al
	*T50
}

func (T55) Name() string { return "own" }
type T56 struct {
	T52
	*T48
}
type T57 struct {
	lib.S
	x
	FileInfo int
}

func (T57) Name() string { return "own" }
type T58 struct {
	*T46
	T54
}
type T59 struct {
	T57
}

func main() {
	_ = T0{}
	_ = T1{}
	_ = T2{}
	_ = T3{}
	_ = T4{}
	_ = T5{}
	_ = T6{}
	_ = T7{}
	_ = T8{}
	_ = T9{}
	_ = T10{}
	_ = T11{}
	_ = T12{}
	_ = T13{}
	_ = T14{}
	_ = T15{}
	_ = T16{}
	_ = T17{}
	_ = T18{}
	_ = T19{}
	_ = T20{}
	_ = T21{}
	_ = T22{}
	_ = T23{}
	_ = T24{}
	_ = T25{}
	_ = T26{}
	_ = T27{}
	_ = T28{}
	_ = T29{}
	_ = T30{}
	_ = T31{}
	_ = T32{}
	_ = T33{}
	_ = T34{}
	_ = T35{}
	_ = T36{}
	_ = T37{}
	_ = T38{}
	_ = T39{}
	_ = T40{}
	_ = T41{}
	_ = T42{}
	_ = T43{}
	_ = T44{}
	_ = T45{}
	_ = T46{}
	_ = T47{}
	_ = T48{}
	_ = T49{}
	_ = T50{}
	_ = T51{}
	_ = T52{}
	_ = T53{}
	_ = T54{}
	_ = T55{}
	_ = T56{}
	_ = T57{}
	_ = T58{}
	_ = T59{}
	println("ok")
}
