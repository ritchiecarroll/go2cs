package main

import (
	"fmt"
	"io/fs"
	"example.com/tp3/lib"
)

var _ fmt.Stringer
var _ fs.FileInfo
var _ lib.X

type Al = lib.FileInfo
type Ax = lib.X
type x struct{ fs.FileInfo }
type T0 struct {
	lib.Y
}
type T1 struct {
	T0
	lib.FileInfo
	lib.X
}
type T2 struct {
	lib.S
	lib.Z
	*T1
}
type T3 struct {
	error
	T0
}

func (T3) Name() string { return "own" }
type T4 struct {
	*T2
}
type T5 struct {
	lib.Y
	FileInfo int
}
type T6 struct {
	T2
}
type T7 struct {
	T6
	T0
}
type T8 struct {
	*T3
	lib.W
}

func (T8) Name() string { return "own" }
type T9 struct {
	T5
}
type T10 struct {
	*T3
	T2
}
type T11 struct {
	T5
	T6
	T9
}

func (T11) Name() string { return "own" }
type T12 struct {
	*T2
	*lib.X
}
type T13 struct {
	*T4
	fmt.Stringer
	T6
}
type T14 struct {
	*T2
	Al
	T13
}
type T15 struct {
	lib.S
	lib.Y
}
type T16 struct {
	*lib.Y
	T9
}
type T17 struct {
	*lib.X
}
type T18 struct {
	lib.FileInfo
}
type T19 struct {
	*T11
	T15
}
type T20 struct {
	T11
	Ax
}
type T21 struct {
	lib.Z
}

func (T21) Name() string { return "own" }
type T22 struct {
	T19
}
type T23 struct {
	lib.FileInfo
	T15
	T14
}

func (T23) Name() string { return "own" }
type T24 struct {
	T19
	T12
}
type T25 struct {
	*T15
	T19
	lib.Z
}
type T26 struct {
	T14
	T24
	T25
}

func (T26) Name() string { return "own" }
type T27 struct {
	T25
	x
}
type T28 struct {
	*T25
}
type T29 struct {
	T24
}
type T30 struct {
	T29
}
type T31 struct {
	T24
	T28
	*T23
}
type T32 struct {
	*lib.FileInfo
	*T22
	*lib.X
}
type T33 struct {
	T23
	T29
}

func (T33) Name() string { return "own" }
type T34 struct {
	T25
}
type T35 struct {
	T25
	*T32
}
type T36 struct {
	T31
}

func (T36) Name() string { return "own" }
type T37 struct {
	*Al
	*T25
	*T35
}
type T38 struct {
	T36
	*T26
	*T29
	FileInfo int
}
type T39 struct {
	*T29
	*Al
}
type T40 struct {
	*lib.Y
}
type T41 struct {
	T40
	T29
	*Al
}

func (T41) Name() string { return "own" }
type T42 struct {
	T33
}
type T43 struct {
	T31
}
type T44 struct {
	*T42
}
type T45 struct {
	T34
	T37
}
type T46 struct {
	T45
	T43
}
type T47 struct {
	T44
	FileInfo int
}

func (T47) Name() string { return "own" }
type T48 struct {
	T39
	T46
	T42
}
type T49 struct {
	lib.FileInfo
}
type T50 struct {
	*T44
	T42
	T39
}
type T51 struct {
	T47
}

func (T51) Name() string { return "own" }
type T52 struct {
	lib.FileInfo
}
type T53 struct {
	error
	T51
	T48
	FileInfo int
}
type T54 struct {
	fmt.Stringer
}

func (T54) Name() string { return "own" }
type T55 struct {
	T47
}

func (T55) Name() string { return "own" }
type T56 struct {
	lib.S
	T48
	lib.W
}
type T57 struct {
	*T55
	*T54
	FileInfo int
}

func (T57) Name() string { return "own" }
type T58 struct {
	T51
}

func (T58) Name() string { return "own" }
type T59 struct {
	*T56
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
