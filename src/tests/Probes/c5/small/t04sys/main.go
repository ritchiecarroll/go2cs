// Files, directories, logging, environment and errors of the operating system.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"text/template"
	"time"
)

type entry struct {
	path string
	size int64
	dir  bool
}
type countingWriter struct {
	io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.Writer.Write(p)
	c.n += int64(n)
	return n, err
}

type upper struct{ r io.Reader }

func (u upper) Read(p []byte) (n int, err error) {
	n, err = u.r.Read(p)
	copy(p, bytes.ToUpper(p[:n]))
	return
}

type level = slog.Level

var tmpl = template.Must(template.New("r").Funcs(template.FuncMap{"up": strings.ToUpper, "add": func(a, b int) int { return a + b }}).Parse(
	`{{define "row"}}{{.Name | up | printf "%-6s"}}|{{range $i, $t := .Tags}}{{if $i}}, {{end}}{{add $i 1}}:{{$t}}{{else}}none{{end}}{{end -}}
{{range .}}{{template "row" .}}{{with .Note}} ({{.}}){{end}}
{{end}}{{len .}} rows, {{(index . 0).Name}}{{if and (gt (len .) 1) (not false)}} etc{{end}}
`))

func main() {
	log.SetFlags(0)
	log.SetOutput(os.Stdout)
	log.SetPrefix("# ")
	dir, err := os.MkdirTemp("", "t04")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	files := map[string]string{"a.txt": "one\ntwo two\n\nthree", "sub/b.go": "package b\n", "sub/deep/c.txt": strings.Repeat("x", 1500), "z.md": ""}
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			log.Println(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o640); err != nil {
			log.Println(err)
		}
	}
	var es []entry
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == "deep" {
			return filepath.SkipDir
		}
		info, err := d.Info()
		rel, _ := filepath.Rel(dir, p)
		e := entry{path: filepath.ToSlash(rel), dir: d.IsDir()}
		if !e.dir {
			e.size = info.Size()
		}
		es = append(es, e)
		return err
	})
	fmt.Println(es, err)
	f, err := os.OpenFile(filepath.Join(dir, "a.txt"), os.O_APPEND|os.O_RDWR, 0)
	fmt.Println(err)
	fmt.Fprintf(f, "\nfour %d", 4)
	pos, _ := f.Seek(4, io.SeekStart)
	buf := make([]byte, 7)
	n, err := io.ReadFull(f, buf)
	fmt.Println(pos, n, err, string(buf))
	f.Seek(0, 0)
	sc := bufio.NewScanner(f)
	for i := 1; sc.Scan(); i++ {
		if t := strings.TrimSpace(sc.Text()); t != "" {
			fmt.Printf("%d:%s ", i, t)
		}
	}
	fmt.Println(sc.Err(), f.Close(), f.Close() != nil)
	ws := bufio.NewScanner(strings.NewReader("a bb  ccc"))
	ws.Split(bufio.ScanWords)
	cnt := 0
	for ws.Scan() {
		cnt += len(ws.Text())
	}
	_, err = os.Open(filepath.Join(dir, "nope"))
	var pe *fs.PathError
	fmt.Println(cnt, errors.Is(err, fs.ErrNotExist), os.IsNotExist(err), errors.As(err, &pe), pe.Op, filepath.Base(pe.Path), pe.Err)
	st, err := os.Stat(filepath.Join(dir, "sub"))
	fmt.Println(st.IsDir(), st.Mode().IsRegular(), st.Name(), err, fs.FileMode(0o640), time.Since(st.ModTime()) < time.Hour)
	ms, _ := filepath.Glob(filepath.Join(dir, "*.??*"))
	for i := range ms {
		ms[i] = filepath.Base(ms[i])
	}
	sort.Strings(ms)
	des, _ := os.ReadDir(dir)
	fmt.Println(ms, len(des), des[1].Name(), des[1].IsDir(), os.Rename(filepath.Join(dir, "z.md"), filepath.Join(dir, "y.md")), os.Remove(filepath.Join(dir, "sub")) != nil)
	cw := &countingWriter{Writer: io.Discard}
	var sb strings.Builder
	k, err := io.Copy(io.MultiWriter(cw, &sb), io.LimitReader(upper{io.MultiReader(strings.NewReader("abc"), strings.NewReader("defgh"))}, 6))
	fmt.Println(k, err, cw.n, sb.String())
	pr, pw := io.Pipe()
	go func() { fmt.Fprint(pw, "through a pipe"); pw.CloseWithError(errors.New("closed")) }()
	all, err := io.ReadAll(pr)
	fmt.Println(string(all), err)
	sub := os.DirFS(dir)
	b, err := fs.ReadFile(sub, "sub/b.go")
	fmt.Printf("%q %v\n", b, err)
	os.Setenv("T04_NAME", "val")
	v, ok := os.LookupEnv("T04_MISSING")
	fmt.Println(os.Getenv("T04_NAME"), v == "", ok, os.ExpandEnv("$T04_NAME-${T04_NAME}"), len(os.Args), runtime.GOOS != "", runtime.NumCPU() > 0)
	h := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level(slog.LevelInfo), ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}}))
	h.With("app", "t04").WithGroup("req").Info("hello world", "n", 3, slog.Duration("d", 1500*time.Millisecond), "err", errors.New("e x"))
	h.Debug("hidden")
	log.Printf("%s %d", "logged", 1)
	log.New(os.Stdout, "[x] ", log.Lmsgprefix).Println("a", 1)
	re := regexp.MustCompile(`(?P<user>\w+)@(\w+)\.com`)
	txt := "bob@site.com, ann@corp.com; bad@x"
	fmt.Println(re.FindAllString(txt, -1), re.FindStringSubmatch(txt)[re.SubexpIndex("user")], re.ReplaceAllString(txt, "$2/${user}"), re.ReplaceAllStringFunc(txt, strings.ToUpper), re.FindAllStringSubmatchIndex(txt, 1))
	type row struct {
		Name, Note string
		Tags       []string
	}
	if err := tmpl.Execute(os.Stdout, []row{{"ann", "x<y", []string{"p", "q"}}, {Name: "bob"}}); err != nil {
		fmt.Println(err)
	}
	out, err := exec.Command("echo", "from", "echo").Output()
	fmt.Printf("%q %v\n", out, err)
	cmd := exec.Command("sh", "-c", "cat; echo err >&2; exit 3")
	cmd.Stdin = strings.NewReader("in")
	var eb bytes.Buffer
	cmd.Stderr = &eb
	out, err = cmd.Output()
	var ee *exec.ExitError
	fmt.Printf("%q %q %v %v\n", out, eb.String(), err, errors.As(err, &ee) && ee.ExitCode() == 3)
	_, err = exec.LookPath("no-such-program-x")
	fmt.Println(err)
	defer fmt.Println("deferred runs before Exit? no")
	os.RemoveAll(dir)
	_, err = os.Stat(dir)
	fmt.Println(os.IsNotExist(err))
	os.Exit(3)
}
