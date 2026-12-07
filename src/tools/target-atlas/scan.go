// Command scan is the Target Atlas PREDICTED arm: it grades each listed module from the files go2cs would
// actually convert, without converting anything.
//
// For every module it runs `go list -e -deps -json ./...` from a writable copy of the module, once per GOOS
// (linux, windows, darwin), at the build tags go2cs applies to modules (safe,purego,noasm) and with cgo off,
// as go2cs loads a module unless -cgo is passed. A second load with cgo on finds the packages that only build
// with cgo. Each non-standard-library package in the closure gets one class, the worst of its signals:
//
//	wall  in the module's own packages, a function with no Go body and no //go:linkname (assembly the tags
//	      did not deselect: unless it is a trampoline go2cs forwards, it converts to a stub that throws when
//	      called); C++, Objective-C or Fortran files in a package that needs cgo
//	risk  the same body-less function in a dependency (reached only if called); //go:linkname to a
//	      standard-library symbol; reflect.SliceHeader or StringHeader; arithmetic on a uintptr made from an
//	      unsafe.Pointer; unsafe.Add; a package that only builds with cgo (needs -cgo)
//	cost  own module only: over 20 kLOC, over 6 direct requirements, or 10+ files importing reflect
//	clean none of the above
//
// A module's tier is the worst class over its own packages and every non-standard-library package its own
// packages import (D wall, C risk, B cost, A clean); the package that sets the tier is reported. Cost signals
// describe the module itself, so a dependency contributes only wall or risk.
//
// usage: scan <modules.tsv> <first-rank> <last-rank> <work-dir> > predicted.tsv
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var tags = "safe,purego,noasm"
var gooses = []string{"linux", "windows", "darwin"}

type pkg struct {
	ImportPath string
	Dir        string
	Standard   bool
	Module     *struct{ Path string }
	GoFiles    []string
	CgoFiles   []string
	CXXFiles   []string
	MFiles     []string
	FFiles     []string
	Imports    []string
	Error      *struct{ Err string }
}

const (
	clean = iota
	cost
	risk
	wall
)

var className = []string{"clean", "cost", "risk", "wall"}
var tierOf = []string{"A", "B", "C", "D"}

type finding struct {
	class   int
	signals map[string]int
}

func (f *finding) add(sig string, class, n int) {
	if n <= 0 {
		return
	}
	f.signals[sig] += n
	if class > f.class {
		f.class = class
	}
}

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "usage: scan <modules.tsv> <first-rank> <last-rank> <work-dir>")
		os.Exit(2)
	}
	first, _ := strconv.Atoi(os.Args[2])
	last, _ := strconv.Atoi(os.Args[3])
	work := os.Args[4]
	// each module is copied into <work>/scan; a missing work dir would fail every row on the copy, not stop the run
	if err := os.MkdirAll(work, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	list, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer list.Close()
	fmt.Println("#rank\tmodule\tversion\ttier\tbound_by\tbound_class\town_pkgs\tclosure_pkgs\tkloc\trequires\treflect_files\tsignals")
	sc := bufio.NewScanner(list)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		rank, _ := strconv.Atoi(f[0])
		if rank < first || rank > last {
			continue
		}
		row, err := scanModule(work, f[1], f[2])
		if err != nil {
			fmt.Printf("%d\t%s\t%s\t?\t-\t-\t0\t0\t0\t0\t0\tscan-failed: %s\n", rank, f[1], f[2], oneLine(err.Error()))
			continue
		}
		fmt.Printf("%d\t%s\t%s\t%s\n", rank, f[1], f[2], row)
		fmt.Fprintf(os.Stderr, "rank %d %s: %s\n", rank, f[1], strings.SplitN(row, "\t", 3)[0:2])
	}
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

func scanModule(work, mod, ver string) (string, error) {
	out, err := exec.Command("go", "mod", "download", "-json", mod+"@"+ver).Output()
	if err != nil {
		return "", fmt.Errorf("download: %v", err)
	}
	var dl struct{ Dir, GoMod string }
	if err := json.Unmarshal(out, &dl); err != nil || dl.Dir == "" {
		return "", fmt.Errorf("download: no Dir")
	}
	// the module cache is read-only and go list may need to record sums: work on a copy
	dir := filepath.Join(work, "scan")
	os.RemoveAll(dir)
	if err := exec.Command("cp", "-r", dl.Dir, dir).Run(); err != nil {
		return "", fmt.Errorf("copy: %v", err)
	}
	exec.Command("chmod", "-R", "u+w", dir).Run()
	defer os.RemoveAll(dir)
	// a module published without a go.mod (pkg/errors v0.9.1) is a module of that path with no requirements,
	// which is how the go command treats it as a dependency
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); os.IsNotExist(err) {
		os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+mod+"\n"), 0o644)
	}
	// a replace by a local path names a directory of the repository, not of the module zip (otel's ./metric);
	// the go command ignores replaces in a dependency's go.mod, so drop them and resolve the versions it requires
	if js, err := exec.Command("go", "mod", "edit", "-json", filepath.Join(dir, "go.mod")).Output(); err == nil {
		var gm struct {
			Replace []struct {
				Old struct{ Path, Version string }
				New struct{ Path, Version string }
			}
		}
		if json.Unmarshal(js, &gm) == nil {
			for _, r := range gm.Replace {
				if r.New.Version == "" { // a directory replacement
					old := r.Old.Path
					if r.Old.Version != "" {
						old += "@" + r.Old.Version
					}
					exec.Command("go", "mod", "edit", "-dropreplace="+old, filepath.Join(dir, "go.mod")).Run()
				}
			}
		}
	}

	cgoOff := map[string]*pkg{}
	cgoOn := map[string]*pkg{}
	for _, goos := range gooses {
		for _, cgo := range []string{"0", "1"} {
			ps, err := goList(dir, goos, cgo)
			if err != nil {
				return "", err
			}
			dst := cgoOff
			if cgo == "1" {
				dst = cgoOn
			}
			for _, p := range ps {
				key := goos + "|" + p.ImportPath
				dst[key] = p
			}
		}
	}

	findings := map[string]*finding{} // by import path, union over GOOS
	get := func(ip string) *finding {
		if findings[ip] == nil {
			findings[ip] = &finding{signals: map[string]int{}}
		}
		return findings[ip]
	}
	own := map[string]bool{}
	reflectFiles, lines := 0, 0
	seenFile := map[string]bool{}
	for key, on := range cgoOn {
		if on.Standard {
			continue
		}
		off := cgoOff[key]
		fd := get(on.ImportPath)
		if on.Module != nil && on.Module.Path == mod {
			own[on.ImportPath] = true
		}
		// needs cgo: with cgo off the package does not load, or loads without the files cgo selects
		if needsCgo(on, off) {
			fd.add("needs-cgo", risk, 1)
			fd.add("cgo-cxx/objc/fortran", wall, len(on.CXXFiles)+len(on.MFiles)+len(on.FFiles))
		}
		if off == nil || off.Error != nil {
			continue
		}
		for _, name := range off.GoFiles {
			path := filepath.Join(off.Dir, name)
			s := scanFile(path)
			for sig, n := range s.signals {
				// A dependency's body-less function is reached only if the module calls it, and some are
				// assembly trampolines go2cs turns into forwarders: a risk there, a wall in the module's own code.
				if sig == "bodyless-func" && !own[on.ImportPath] {
					fd.add("dep-bodyless-func", risk, n)
					continue
				}
				fd.add(sig, sigClass[sig], n)
			}
			if own[on.ImportPath] && !seenFile[path] {
				seenFile[path] = true
				lines += s.lines
				if s.reflect {
					reflectFiles++
				}
			}
		}
	}

	requires := countRequires(filepath.Join(dir, "go.mod"))
	modCost := &finding{signals: map[string]int{}}
	kloc := float64(lines) / 1000
	if kloc > 20 {
		modCost.add("size>20kLOC", cost, 1)
	}
	if requires > 6 {
		modCost.add("requires>6", cost, 1)
	}
	if reflectFiles >= 10 {
		modCost.add("reflect-heavy", cost, 1)
	}

	// the tier: worst class over own packages (all classes) and closure packages (wall and risk only)
	tier, bound, boundClass := modCost.class, "(module)", className[modCost.class]
	paths := make([]string, 0, len(findings))
	for ip := range findings {
		paths = append(paths, ip)
	}
	sort.Strings(paths)
	all := map[string]int{}
	for k, v := range modCost.signals {
		all[k] += v
	}
	for _, ip := range paths {
		fd := findings[ip]
		c := fd.class
		if !own[ip] && c < risk {
			c = clean
		}
		if c > tier {
			tier, bound, boundClass = c, ip, className[c]
		}
		if own[ip] || fd.class >= risk {
			for k, v := range fd.signals {
				if own[ip] || sigClass[k] >= risk {
					all[k] += v
				}
			}
		}
	}
	if tier == clean {
		bound, boundClass = "-", "-"
	}
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sigs []string
	for _, k := range keys {
		sigs = append(sigs, fmt.Sprintf("%s:%d", k, all[k]))
	}
	sigText := strings.Join(sigs, ",")
	if sigText == "" {
		sigText = "-"
	}
	return fmt.Sprintf("%s\t%s\t%s\t%d\t%d\t%.1f\t%d\t%d\t%s", tierOf[tier], bound, boundClass,
		len(own), len(findings)-len(own), kloc, requires, reflectFiles, sigText), nil
}

var sigClass = map[string]int{
	"bodyless-func":       wall,
	"dep-bodyless-func":   risk,
	"linkname-std":        risk,
	"slice/string-header": risk,
	"uintptr-arith":       risk,
	"unsafe.Add":          risk,
}

func goList(dir, goos, cgo string) ([]*pkg, error) {
	cmd := exec.Command("go", "list", "-e", "-deps", "-json", "-tags", tags, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED="+cgo, "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local", "GOWORK=off")
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		msg := ""
		if ee, ok := err.(*exec.ExitError); ok {
			msg = string(ee.Stderr)
		}
		return nil, fmt.Errorf("go list %s cgo=%s: %v %s", goos, cgo, err, msg)
	}
	var ps []*pkg
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var p pkg
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		ps = append(ps, &p)
	}
	return ps, nil
}

type fileScan struct {
	signals map[string]int
	lines   int
	reflect bool
}

var fileCache = map[string]fileScan{}

func scanFile(path string) fileScan {
	if s, ok := fileCache[path]; ok {
		return s
	}
	s := fileScan{signals: map[string]int{}}
	src, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	s.lines = strings.Count(string(src), "\n")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		fileCache[path] = s
		return s
	}
	unsafeName, reflectName := "", ""
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		name := ""
		if im.Name != nil {
			name = im.Name.Name
		}
		switch p {
		case "unsafe":
			unsafeName = orDefault(name, "unsafe")
		case "reflect":
			reflectName = orDefault(name, "reflect")
			s.reflect = true
		}
	}
	// //go:linkname directives: local name -> target
	linknamed := map[string]bool{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			fields := strings.Fields(c.Text)
			if len(fields) >= 2 && fields[0] == "//go:linkname" {
				linknamed[fields[1]] = true
				if len(fields) >= 3 && isStdTarget(fields[2]) {
					s.signals["linkname-std"]++
				}
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Body == nil && !linknamed[x.Name.Name] {
				s.signals["bodyless-func"]++
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				if reflectName != "" && id.Name == reflectName && (x.Sel.Name == "SliceHeader" || x.Sel.Name == "StringHeader") {
					s.signals["slice/string-header"]++
				}
				if unsafeName != "" && id.Name == unsafeName && x.Sel.Name == "Add" {
					s.signals["unsafe.Add"]++
				}
			}
		case *ast.BinaryExpr:
			if (x.Op == token.ADD || x.Op == token.SUB) && unsafeName != "" &&
				(isUintptrOfPointer(x.X, unsafeName) || isUintptrOfPointer(x.Y, unsafeName)) {
				s.signals["uintptr-arith"]++
			}
		}
		return true
	})
	fileCache[path] = s
	return s
}

func orDefault(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// isStdTarget: the linkname target's package path has no dot in its first element, i.e. the standard library
func isStdTarget(target string) bool {
	i := strings.LastIndex(target, ".")
	if i <= 0 {
		return false
	}
	pkgPath := target[:i]
	first := strings.SplitN(pkgPath, "/", 2)[0]
	return !strings.Contains(first, ".")
}

// isUintptrOfPointer matches uintptr(unsafe.Pointer(...)) and uintptr(p) where the argument is an unsafe.Pointer call
func isUintptrOfPointer(e ast.Expr, unsafeName string) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "uintptr" {
		return false
	}
	inner, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := inner.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == unsafeName && sel.Sel.Name == "Pointer"
}

func countRequires(gomod string) int {
	data, err := os.ReadFile(gomod)
	if err != nil {
		return 0
	}
	n, inBlock := 0, false
	for _, l := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(t, "require ("):
			inBlock = true
		case inBlock && t == ")":
			inBlock = false
		case inBlock && t != "" && !strings.HasPrefix(t, "//") && !strings.Contains(t, "// indirect"):
			n++
		case strings.HasPrefix(t, "require ") && !strings.Contains(t, "// indirect"):
			n++
		}
	}
	return n
}

// needsCgo reports whether a package only builds with cgo: it has cgo files, and with cgo off it does not load,
// loads without the files cgo selects, or loads a stub in their place. A stub is a file only the cgo-off load
// selects whose build constraint names cgo (go-sqlite3's static_mock.go, `//go:build !cgo`, whose every method
// returns "requires cgo"): that package compiles with cgo off and does nothing. The two loads differ only in
// CGO_ENABLED, so a file only one of them selects is one cgo decides; naming cgo is what marks it as the stub
// rather than as an ordinary file of the package.
func needsCgo(on, off *pkg) bool {
	if len(on.CgoFiles) == 0 {
		return false
	}
	if off == nil || off.Error != nil || len(off.GoFiles) == 0 {
		return true
	}
	onFiles := map[string]bool{}
	for _, name := range on.GoFiles {
		onFiles[name] = true
	}
	for _, name := range off.GoFiles {
		if !onFiles[name] && constraintNamesCgo(filepath.Join(off.Dir, name)) {
			return true
		}
	}
	return false
}

// constraintNamesCgo reports whether the file's //go:build line names the cgo tag.
func constraintNamesCgo(path string) bool {
	src, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			break
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return false
		}
		named := false
		expr.Eval(func(tag string) bool {
			named = named || tag == "cgo"
			return true
		})
		return named
	}
	return false
}
