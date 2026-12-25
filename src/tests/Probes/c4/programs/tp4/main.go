package main

import (
	"fmt"
	"io/fs"
	"example.com/tp4/lib"
)

var _ fmt.Stringer
var _ fs.FileInfo
var _ lib.X

type Al = lib.FileInfo
type Ax = lib.X
type x struct{ fs.FileInfo }
type T0 struct {
	lib.D
	FileInfo int
}
type T1 struct {
	lib.FileInfo
}
type T2 struct {
	*lib.X
	lib.S
}
type T3 struct {
	*lib.FileInfo
}
type T4 struct {
	*T1
}
type T5 struct {
	error
	fmt.Stringer
}
type T6 struct {
	T0
	*lib.Y
	T4
}
type T7 struct {
	Ax
}

func (T7) Name() string { return "own" }
type T8 struct {
	T2
	lib.X
	T1
}
type T9 struct {
	error
	T0
	T1
}
type T10 struct {
	*Al
}
type T11 struct {
	*lib.Y
	FileInfo int
}
type T12 struct {
	T4
	T5
}
type T13 struct {
	*T3
	FileInfo int
}
type T14 struct {
	T13
}
type T15 struct {
	T13
	*T9
}
type T16 struct {
	T7
	FileInfo int
}

func (T16) Name() string { return "own" }
type T17 struct {
	T5
}
type T18 struct {
	lib.S
}

func (T18) Name() string { return "own" }
type T19 struct {
	*lib.X
	lib.FileInfo
}

func (T19) Name() string { return "own" }
type T20 struct {
	*T14
	*T10
}

func (T20) Name() string { return "own" }
type T21 struct {
	T12
	lib.D
}
type T22 struct {
	*T12
	*T21
	lib.Y
}

func (T22) Name() string { return "own" }
type T23 struct {
	T12
	lib.W
}
type T24 struct {
	T16
}
type T25 struct {
	fmt.Stringer
	T19
}
type T26 struct {
	T21
	lib.Z
}

func (T26) Name() string { return "own" }
type T27 struct {
	lib.S
	FileInfo int
}

func (T27) Name() string { return "own" }
type T28 struct {
	T25
}

func (T28) Name() string { return "own" }
type T29 struct {
	T22
}

func (T29) Name() string { return "own" }
type T30 struct {
	lib.S
}
type T31 struct {
	*T19
	error
}

func (T31) Name() string { return "own" }
type T32 struct {
	T22
	lib.FileInfo
}
type T33 struct {
	T31
	Al
	T23
	FileInfo int
}

func (T33) Name() string { return "own" }
type T34 struct {
	Ax
	T26
}

func (T34) Name() string { return "own" }
type T35 struct {
	lib.D
	T26
	FileInfo int
}
type T36 struct {
	lib.S
	T31
	T32
}
type T37 struct {
	*T31
	lib.FileInfo
	T27
}
type T38 struct {
	fmt.Stringer
	T30
	T27
}
type T39 struct {
	T30
	*T38
	T36
}
type T40 struct {
	*T38
	T28
	T32
}
type T41 struct {
	T29
}
type T42 struct {
	T38
}

func (T42) Name() string { return "own" }
type T43 struct {
	*T32
	*lib.FileInfo
}
type T44 struct {
	T39
	T33
}
type T45 struct {
	*T43
	FileInfo int
}
type T46 struct {
	T44
}

func (T46) Name() string { return "own" }
type T47 struct {
	*Al
	T41
	FileInfo int
}
type T48 struct {
	*T37
}
type T49 struct {
	*T45
	*T46
	T38
}
type T50 struct {
	lib.FileInfo
}

func (T50) Name() string { return "own" }
type T51 struct {
	x
	T48
	*T47
	FileInfo int
}
type T52 struct {
	lib.X
	T42
	T45
}

func (T52) Name() string { return "own" }
type T53 struct {
	T41
	T48
	Al
}
type T54 struct {
	*T49
}
type T55 struct {
	lib.Y
	FileInfo int
}
type T56 struct {
	T47
	T54
}
type T57 struct {
	lib.Y
	T56
}

func (T57) Name() string { return "own" }
type T58 struct {
	T47
	T56
	FileInfo int
}
type T59 struct {
	fmt.Stringer
	fs.FileInfo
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
