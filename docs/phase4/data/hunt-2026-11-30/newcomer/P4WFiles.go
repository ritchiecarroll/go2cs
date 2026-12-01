// A file organizer CLI: temp dirs, walking, copying, embed.
package main

import (
	"bufio"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed data/hello.txt
var hello string

//go:embed data
var dataFS embed.FS

//go:embed data/app.cfg
var cfg []byte

func main() {
	fmt.Printf("%q %q\n", hello, cfg)
	entries, _ := dataFS.ReadDir("data")
	for _, e := range entries {
		info, _ := e.Info()
		fmt.Println("embed", e.Name(), e.IsDir(), info.Size(), info.Mode().IsRegular())
	}
	b, err := dataFS.ReadFile("data/missing.txt")
	fmt.Println(len(b), err, errors.Is(err, fs.ErrNotExist))
	fs.WalkDir(dataFS, ".", func(p string, d fs.DirEntry, err error) error {
		fmt.Println("walk-embed", p, d.IsDir())
		return nil
	})
	matches, _ := fs.Glob(dataFS, "data/*.txt")
	fmt.Println(matches)

	dir, err := os.MkdirTemp("", "organizer-*")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)
	rel := func(p string) string { r, _ := filepath.Rel(dir, p); return filepath.ToSlash(r) }
	for _, name := range []string{"a.txt", "b.log", "sub/c.txt", "sub/deep/d.TXT", "sub/e"} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("content of "+name+"\n"), 0o644); err != nil {
			fmt.Println(err)
		}
	}
	var found []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "deep" {
			found = append(found, "skip:"+rel(p))
			return filepath.SkipDir
		}
		found = append(found, rel(p))
		return nil
	})
	fmt.Println(found)
	var walked []string
	filepath.Walk(filepath.Join(dir, "sub"), func(p string, info os.FileInfo, err error) error {
		walked = append(walked, fmt.Sprintf("%s:%v:%d", rel(p), info.IsDir(), info.Size()))
		return nil
	})
	fmt.Println(walked)
	gl, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	for i := range gl {
		gl[i] = rel(gl[i])
	}
	fmt.Println(gl)

	// organize by extension
	byExt := map[string][]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if !d.IsDir() {
			ext := strings.ToLower(filepath.Ext(p))
			byExt[ext] = append(byExt[ext], filepath.Base(p))
		}
		return nil
	})
	keys := make([]string, 0, len(byExt))
	for k := range byExt {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%q: %v\n", k, byExt[k])
	}

	// copy, append, rename, stat errors
	src := filepath.Join(dir, "a.txt")
	dst := filepath.Join(dir, "copy.txt")
	in, _ := os.Open(src)
	out, _ := os.Create(dst)
	n, err := io.Copy(out, in)
	in.Close()
	out.Close()
	fmt.Println("copied", n, err)
	f, _ := os.OpenFile(dst, os.O_APPEND|os.O_WRONLY, 0)
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "line %d\n", 2)
	w.WriteString("line 3\n")
	w.Flush()
	f.Close()
	data, _ := os.ReadFile(dst)
	fmt.Printf("%q\n", data)
	err = os.Rename(dst, filepath.Join(dir, "sub", "moved.txt"))
	fmt.Println("rename", err)
	_, err = os.Stat(dst)
	fmt.Println(errors.Is(err, os.ErrNotExist), os.IsNotExist(err))
	var pe *fs.PathError
	if errors.As(err, &pe) {
		fmt.Println("op", pe.Op, "base", filepath.Base(pe.Path), "err", pe.Err)
	}
	err = os.Remove(filepath.Join(dir, "sub"))
	fmt.Println("remove nonempty:", err != nil)
	_, err = os.ReadFile(filepath.Join(dir, "nope", "x"))
	fmt.Println(strings.Replace(err.Error(), dir, "<dir>", 1))
	err = os.Mkdir(filepath.Join(dir, "a.txt"), 0o755)
	fmt.Println(errors.Is(err, fs.ErrExist))
	st, _ := os.Stat(src)
	fmt.Println(st.Name(), st.Size(), st.Mode().Perm(), st.IsDir())
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		fmt.Print(e.Name(), " ", e.Type().IsDir(), "; ")
	}
	fmt.Println()

	// readers
	r := io.MultiReader(strings.NewReader("ab"), strings.NewReader("cd"))
	var tee strings.Builder
	all, _ := io.ReadAll(io.TeeReader(io.LimitReader(r, 3), &tee))
	fmt.Println(string(all), tee.String())
	sr := io.NewSectionReader(strings.NewReader("0123456789"), 2, 5)
	p := make([]byte, 3)
	k, err := sr.ReadAt(p, 3)
	fmt.Println(k, err, string(p[:k]))
	pr, pw := io.Pipe()
	go func() { fmt.Fprint(pw, "through pipe"); pw.CloseWithError(errors.New("custom close")) }()
	got, err := io.ReadAll(pr)
	fmt.Println(string(got), err)
	k2, err := io.ReadFull(strings.NewReader("ab"), make([]byte, 4))
	fmt.Println(k2, err, err == io.ErrUnexpectedEOF)
	sc := bufio.NewScanner(strings.NewReader("one two  three"))
	sc.Split(bufio.ScanWords)
	for sc.Scan() {
		fmt.Print("[", sc.Text(), "]")
	}
	fmt.Println()
	br := bufio.NewReader(strings.NewReader("x\ny"))
	l1, err1 := br.ReadString('\n')
	l2, err2 := br.ReadString('\n')
	fmt.Printf("%q %v %q %v\n", l1, err1, l2, err2)
	fmt.Println(filepath.Clean("a/../b/./c//"), filepath.Join("a", "", "/b"), path.Base("/x/y.tar.gz"), filepath.Ext("y.tar.gz"), filepath.IsAbs("/a"))
	fmt.Println(filepath.Match("*.go", "main.go"), strings.TrimSuffix("y.tar.gz", filepath.Ext("y.tar.gz")))
	d1, f1 := filepath.Split("/a/b/c.txt")
	fmt.Println(d1, f1, filepath.SplitList("a:b:c"))
	wd, _ := os.Getwd()
	fmt.Println(filepath.IsAbs(wd), os.Getenv("P4W_UNSET") == "", len(os.Args))
	v, ok := os.LookupEnv("P4W_UNSET")
	fmt.Printf("%q %v\n", v, ok)
	os.Setenv("P4W_X", "1")
	fmt.Println(os.ExpandEnv("x=$P4W_X ${P4W_X}y $NOPE_P4W."), os.Expand("$a-$b", func(s string) string { return strings.ToUpper(s) }))
}
