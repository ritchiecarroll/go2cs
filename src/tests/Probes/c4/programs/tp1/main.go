package main

import (
	"fmt"
	"io/fs"
	"example.com/tp1/lib"
)

var _ fmt.Stringer
var _ fs.FileInfo
var _ lib.X

type Al = lib.FileInfo
type Ax = lib.X
type x struct{ fs.FileInfo }
type T0 struct {
	lib.FileInfo
}
type T1 struct {
	Ax
	error
}

func (T1) Name() string { return "own" }
type T2 struct {
	error
}
type T3 struct {
	T2
}
type T4 struct {
	T1
}
type T5 struct {
	*lib.X
	FileInfo int
}
type T6 struct {
	Al
	T4
}
type T7 struct {
	*T0
	*T4
}

func (T7) Name() string { return "own" }
type T8 struct {
	T4
}
type T9 struct {
	*T0
	*T6
	FileInfo int
}
type T10 struct {
	T1
	lib.S
	T4
}
type T11 struct {
	T10
	T4
	*T3
	FileInfo int
}
type T12 struct {
	T3
	T8
}

func (T12) Name() string { return "own" }
type T13 struct {
	*T7
}
type T14 struct {
	T8
}
type T15 struct {
	*T9
	*lib.Y
	T14
}

func (T15) Name() string { return "own" }
type T16 struct {
	T8
}
type T17 struct {
	*lib.X
	T6
	lib.FileInfo
}
type T18 struct {
	T14
	*T6
	fmt.Stringer
	FileInfo int
}

func (T18) Name() string { return "own" }
type T19 struct {
	*T15
	FileInfo int
}
type T20 struct {
	*Al
	T16
	T11
}
type T21 struct {
	T9
	*T10
}
type T22 struct {
	T17
}
type T23 struct {
	T14
	*T21
	lib.W
}
type T24 struct {
	*lib.FileInfo
	T13
}
type T25 struct {
	T16
}
type T26 struct {
	T19
	lib.X
}
type T27 struct {
	T19
	T15
	T24
	FileInfo int
}

func (T27) Name() string { return "own" }
type T28 struct {
	T22
}
type T29 struct {
	*T27
	*T28
	x
	FileInfo int
}
type T30 struct {
	*lib.Y
}
type T31 struct {
	Ax
	T19
	FileInfo int
}
type T32 struct {
	T21
	lib.Y
	FileInfo int
}
type T33 struct {
	*T22
}
type T34 struct {
	*T25
	T24
}

func (T34) Name() string { return "own" }
type T35 struct {
	T27
	T32
}
type T36 struct {
	*T29
	T27
}
type T37 struct {
	*T36
	*lib.X
}
type T38 struct {
	*T31
}
type T39 struct {
	*T29
	T37
	T32
}
type T40 struct {
	*T38
	*T31
	T32
}
type T41 struct {
	T37
}
type T42 struct {
	T41
	T40
	*lib.FileInfo
}

func (T42) Name() string { return "own" }
type T43 struct {
	*lib.FileInfo
}
type T44 struct {
	T34
	*T38
	FileInfo int
}
type T45 struct {
	lib.X
}
type T46 struct {
	*T45
	Al
	T41
}
type T47 struct {
	T45
	T38
	lib.FileInfo
}
type T48 struct {
	T43
}
type T49 struct {
	T39
	FileInfo int
}
type T50 struct {
	T41
	T40
	FileInfo int
}
type T51 struct {
	T40
	*lib.X
	FileInfo int
}
type T52 struct {
	*T49
	lib.W
	T44
}
type T53 struct {
	T48
}
type T54 struct {
	T47
	T44
	*T50
}

func (T54) Name() string { return "own" }
type T55 struct {
	lib.FileInfo
	*lib.Y
	lib.W
}
type T56 struct {
	T44
}
type T57 struct {
	T51
	T49
}
type T58 struct {
	*T54
	*T50
	T48
	FileInfo int
}
type T59 struct {
	T50
	FileInfo int
}

func (T59) Name() string { return "own" }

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
