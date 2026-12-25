package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/afero"
)

func tree(f afero.Fs, root string) {
	afero.Walk(f, root, func(p string, i os.FileInfo, err error) error {
		if err != nil {
			fmt.Println("walk", err)
			return nil
		}
		size := i.Size()
		if i.IsDir() {
			size = 0
		}
		fmt.Println(" ", p, i.IsDir(), size, i.Mode())
		return nil
	})
}

func main() {
	mem := afero.NewMemMapFs()
	fmt.Println(mem.MkdirAll("src/a", 0755), afero.WriteFile(mem, "src/a/b", []byte("file b"), 0644), afero.WriteFile(mem, "src/c", []byte("file c"), 0600))
	_, err := mem.Stat("src/d")
	fmt.Println(os.IsNotExist(err), errors.Is(err, fs.ErrNotExist), err)
	tree(mem, "src")
	f, err := mem.OpenFile("src/c", os.O_APPEND|os.O_RDWR, 0)
	n, _ := f.WriteString(" more")
	f.Seek(2, io.SeekStart)
	b, _ := io.ReadAll(f)
	fmt.Println(n, err, string(b), f.Truncate(3), f.Name(), f.Close())
	_, err = f.Write([]byte("x"))
	fmt.Println(err)
	b, err = afero.ReadFile(mem, "src/c")
	fmt.Printf("%q %v\n", b, err)
	fmt.Println(mem.Rename("src/c", "src/e"), mem.Remove("nope"), mem.Chtimes("src/e", time.Unix(5, 0), time.Unix(6, 0)))
	st, _ := mem.Stat("src/e")
	fmt.Println(st.ModTime().UTC(), st.Name())
	ro := afero.NewReadOnlyFs(mem)
	fmt.Println(afero.WriteFile(ro, "x", nil, 0644), ro.Remove("src/e"))
	over := afero.NewCopyOnWriteFs(ro, afero.NewMemMapFs())
	fmt.Println(afero.WriteFile(over, "src/a/b", []byte("changed"), 0644), afero.WriteFile(over, "src/new", []byte("n"), 0644))
	x, _ := afero.ReadFile(over, "src/a/b")
	y, _ := afero.ReadFile(mem, "src/a/b")
	fmt.Println(string(x), string(y))
	names, err := afero.ReadDir(over, "src")
	for _, i := range names {
		fmt.Print(i.Name(), " ")
	}
	fmt.Println(err)
	base := afero.NewBasePathFs(mem, "/src")
	fmt.Println(afero.WriteFile(base, "/in/base", []byte("1"), 0644))
	_, err = base.Open("../../etc/passwd")
	fmt.Println(err)
	re := afero.NewRegexpFs(mem, regexp.MustCompile(`\.txt$`))
	_, err = re.Create("file.html")
	fmt.Println(err)
	af := &afero.Afero{Fs: mem}
	ok, _ := af.Exists("src/e")
	empty, _ := af.IsEmpty("src/a")
	has, _ := af.FileContainsBytes("src/a/b", []byte("le b"))
	d, _ := af.DirExists("src/a")
	fmt.Println(ok, empty, has, d)
	tmp, err := af.TempFile("", "pre-*-post")
	fmt.Println(strings.HasSuffix(tmp.Name(), "-post"), err)
	g, err := afero.Glob(mem, "src/*")
	fmt.Println(g, err)
	iofs := afero.NewIOFS(mem)
	data, err := fs.ReadFile(iofs, "src/a/b")
	fmt.Println(string(data), err)
	fmt.Println(fs.WalkDir(iofs, "src", func(p string, d fs.DirEntry, err error) error { fmt.Print(p, " "); return err }))
	dir, _ := os.MkdirTemp("", "afero")
	defer os.RemoveAll(dir)
	osfs := afero.NewBasePathFs(afero.NewOsFs(), dir)
	fmt.Println(osfs.MkdirAll("p/q", 0755), afero.WriteReader(osfs, "p/q/r.txt", strings.NewReader("real")))
	tree(osfs, "p")
	r, _ := os.ReadFile(filepath.Join(dir, "p/q/r.txt"))
	fmt.Println(string(r), osfs.RemoveAll("p"))
	cache := afero.NewCacheOnReadFs(mem, afero.NewMemMapFs(), time.Minute)
	c, err := afero.ReadFile(cache, "src/a/b")
	fmt.Println(string(c), err, cache.Name(), mem.Name(), ro.Name(), over.Name())
	fmt.Println(mem.RemoveAll("src"))
	tree(mem, "src")
}
