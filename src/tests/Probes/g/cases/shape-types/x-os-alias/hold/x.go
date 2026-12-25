package hold

import (
	. "example.test/xosalias/def"
	"fmt"
	"io/fs"
	"os"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(i os.FileInfo, m os.FileMode, e *os.PathError) fs.FileMode { return m | fs.ModeDir }, map[os.FileMode]os.DirEntry{1: nil}))
}
