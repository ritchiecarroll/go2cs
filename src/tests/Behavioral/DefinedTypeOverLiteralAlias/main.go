package main

import (
	"fmt"
	"io/fs"

	"DefinedTypeOverLiteralAlias/lib"
)

// A defined type over a same-package ALIAS of a literal type is a defined type over that literal: `type DS SA`
// declares what `type XS []fs.FileMode` declares. The alias is no type of its own, so each declaration below
// must take the path its direct spelling (the X twin) takes, for every kind.
type SA = []fs.FileMode
type AR = [2]fs.FileMode
type MA = map[string]fs.FileMode
type CH = chan fs.FileMode
type FA = func(fs.FileMode) bool
type PA = *fs.FileMode
type STA = struct{ M fs.FileMode }
type IA = interface{ IsDir() bool }
type EIA = interface{ fs.DirEntry } // rebound.go binds `fs` to another package
type EA = interface{}
type AA = SA // an alias of an alias

const N = 3

type NA = [N]int // a constant-named length

type DS SA
type DAR AR
type DM MA
type DCH CH
type DF FA
type DP PA
type DST STA
type DI IA
type DE EA
type DAA AA
type DNA NA

type XS []fs.FileMode
type XAR [2]fs.FileMode
type XM map[string]fs.FileMode
type XCH chan fs.FileMode
type XF func(fs.FileMode) bool
type XP *fs.FileMode
type XST struct{ M fs.FileMode }
type XI interface{ IsDir() bool }
type XE interface{}

// Another package's alias of a slice, array, map, chan, pointer or interface: declared from the alias's target.
type LS lib.SA
type LAR lib.AR
type LM lib.MA
type LCH lib.CH
type LP lib.PA
type LI lib.IA

// A directory entry for the interface that embeds fs.DirEntry.
type dirent string

func (d dirent) Name() string               { return string(d) }
func (d dirent) IsDir() bool                { return true }
func (d dirent) Type() fs.FileMode          { return fs.ModeDir }
func (d dirent) Info() (fs.FileInfo, error) { return nil, nil }

// A method on a defined type over an alias: the declaration is a type of its own, not the alias.
func (d DS) dirs() (n int) {
	for _, m := range d {
		if m.IsDir() {
			n++
		}
	}
	return n
}

func (d DCH) take() fs.FileMode { return <-d }

func (d LS) last() fs.FileMode { return d[len(d)-1] }

func main() {
	ds, xs := DS{fs.ModeDir, 0o644}, XS{fs.ModeDir, 0o644}
	fmt.Println("slice:", len(ds), ds[1], ds.dirs(), len(SA(ds)), "|", len(xs), xs[1])

	dar, xar := DAR{fs.ModeDir, fs.ModePerm}, XAR{fs.ModeDir, fs.ModePerm}
	dar[0] = 0o600
	xar[0] = 0o600
	fmt.Println("array:", len(dar), dar[0], dar[1], "|", len(xar), xar[0], xar[1])

	dm, xm := DM{"d": fs.ModeDir}, XM{"d": fs.ModeDir}
	dm["f"] = 0o644
	xm["f"] = 0o644
	fmt.Println("map:", len(dm), dm["d"].IsDir(), dm["f"], "|", len(xm), xm["d"].IsDir(), xm["f"])

	dch, xch := make(DCH, 2), make(XCH, 2)
	dch <- fs.ModeSymlink
	dch <- fs.ModeDir
	xch <- fs.ModeSymlink
	fmt.Println("chan:", len(dch), cap(dch), dch.take().Type() == fs.ModeSymlink, (<-dch).IsDir(), "|", (<-xch).Type() == fs.ModeSymlink)

	df, xf := DF(func(m fs.FileMode) bool { return m.IsDir() }), XF(func(m fs.FileMode) bool { return m.IsDir() })
	fmt.Println("func:", df(fs.ModeDir), df(0o644), "|", xf(fs.ModeDir), xf(0o644))

	m1, m2 := fs.FileMode(0), fs.FileMode(0)
	dp, xp := DP(&m1), XP(&m2)
	*dp = fs.ModeDir | 0o755
	*xp = fs.ModeDir | 0o755
	fmt.Println("pointer:", m1, *dp == m1, "|", m2, *xp == m2)

	dst, xst := DST{M: fs.ModeDir}, XST{M: fs.ModeDir}
	dst.M |= 0o700
	xst.M |= 0o700
	fmt.Println("struct:", dst.M, "|", xst.M)

	var di DI = fs.ModeDir
	var xi XI = fs.ModeDir
	var ia IA = fs.ModeDir // the alias itself; lib declares an identical one
	fmt.Println("interface:", di.IsDir(), "|", xi.IsDir(), "| alias:", ia.IsDir())

	var de DE = 3
	var xe XE = 3
	fmt.Println("empty interface:", de, "|", xe)

	daa := DAA(ds)
	var dna DNA
	dna[2] = 7
	fmt.Println("alias of alias:", len(daa), daa[0].IsDir(), "constant length:", dna, len(dna))

	ls := LS{0o644, fs.ModeDir}
	lar := LAR{fs.ModeDir, fs.ModePerm}
	lm := LM{"d": fs.ModeDir}
	lch := make(LCH, 1)
	lch <- fs.ModeDir
	m3 := fs.FileMode(0)
	lp := LP(&m3)
	*lp = fs.ModeDir | 0o711
	var li LI = fs.ModeDir
	fmt.Println("another package's:", len(ls), ls.last().IsDir(), lar[1], lm["d"].IsDir(), (<-lch).IsDir(), m3, *lp == m3, li.IsDir())

	m4 := fs.FileMode(0)
	rp, rei := RP(&m4), REI(dirent("d"))
	*rp = 0o640
	fmt.Println("another file's qualifier:", m4, *rp == m4, rei.Name(), rei.IsDir(), rei.Type().IsDir(), reboundLib())
}
