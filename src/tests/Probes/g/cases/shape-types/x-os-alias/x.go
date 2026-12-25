package main

import (
	. "example.test/xosalias/def"
	"example.test/xosalias/hold"
	"fmt"
	"io/fs"
	"os"
)

type impl struct{ calls int }

func (*impl) M(fn func(os.FileInfo, os.FileMode, *os.PathError) fs.FileMode, m map[os.FileMode]os.DirEntry) string {
	return fmt.Sprint(fn(nil, 0o644, nil), len(m))
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
