// prepare.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	prepareTime   = 20 * time.Second // for all of it, where a usual program takes 3 to 5 on Cloud Run, and one with net/http 11
	ownTime       = 2 * time.Minute  // the same for our own programs, the first one and the examples: a slow machine must not fail here
	buildMemory   = 768 << 20        // the converter and the Go compiler
	compileMemory = 768 << 20        // the C# compiler, which stays
	maxProgram    = 50 << 20         // the size of a built Go program
	maxPrepared   = 40               // programs kept ready to run
	stoppedAt     = "Stopped"        // how the message of a build begins that a limit ended
)

type server struct {
	image, work, goExe string
	release, goVersion string
	compiler           string // csc.dll
	env                []string
	limits             *limits
	watch              bool // limits by watching, even where control groups work
	bare               bool // no sandbox: only to record our own examples, where a container is built
	runTime            time.Duration
	buildTime          time.Duration

	buildSlots, runSlots chan struct{}
	compileGroup         *group
	goCache              map[string]bool // what the image's Go cache holds

	options    []string            // the C# compiler's, as image.sh recorded them, without the go.* packages
	references map[string]string   // the option for each go.* package
	needs      map[string][]string // the packages each go.* package needs

	mu   sync.Mutex
	jobs map[string]*job
}

// job prepares one source. Several requests may wait for it: a page that prepares and a visitor who
// presses Run, or two visitors with the same program. It stops when the last of them has gone.
//
// With async twins it takes the plain job of the same source, for its Go program and its C#, and compiles again.
type job struct {
	dir    string
	twins  bool
	cancel context.CancelFunc
	users  int
	used   time.Time

	mu     sync.Mutex
	more   *sync.Cond
	events []event
	ended  bool
	ready  bool // both programs are built
}

func (s *server) start() error {
	var err error
	if s.image, err = filepath.Abs(s.image); err != nil {
		return err
	}
	goroot, err := os.ReadFile(filepath.Join(s.image, "goroot"))
	if err != nil {
		return fmt.Errorf("-image is not a folder image.sh made: %w", err)
	}
	s.goExe = filepath.Join(strings.TrimSpace(string(goroot)), "bin", "go")
	compilers, _ := filepath.Glob(filepath.Join(s.image, "dotnet/sdk/*/Roslyn/bincore/csc.dll"))
	if len(compilers) != 1 {
		return fmt.Errorf("%d C# compilers in the image, not one", len(compilers))
	}
	s.compiler = compilers[0]
	s.runTime, s.buildTime = runTime, ownTime
	s.jobs = map[string]*job{}
	// One conversion at a time keeps both processors busy. Runs mostly wait, so they may overlap.
	s.buildSlots, s.runSlots = make(chan struct{}, 1), make(chan struct{}, 2)

	os.RemoveAll(filepath.Join(s.work, "prepared"))
	for _, dir := range []string{"home", "saved", "prepared"} {
		if err := os.MkdirAll(filepath.Join(s.work, dir), 0o755); err != nil {
			return err
		}
	}
	// The environment is written here in full, so nothing of the server's own reaches a build.
	s.env = []string{"HOME=" + filepath.Join(s.work, "home"), "PATH=" + s.image + "/dotnet:" + s.image + "/tool:/usr/bin:/bin",
		"DOTNET_ROOT=" + s.image + "/dotnet", "XDG_CACHE_HOME=" + s.image + "/cache", "GOCACHE=" + s.image + "/cache/go-build",
		"GOPATH=" + s.image + "/gopath", "GOTOOLCHAIN=local", "GOPROXY=off", "GOTELEMETRY=off", "GOENV=off", "CGO_ENABLED=0",
		"LANG=C.UTF-8", "DOTNET_CLI_TELEMETRY_OPTOUT=1",
		// go2cs and the Go tools live for seconds and need not tidy up: a fifth less time for a small program. The
		// second value keeps one that needs much memory as low as before.
		"GOGC=400", "GOMEMLIMIT=450MiB"}
	if err := s.readCompilerOptions(); err != nil {
		return err
	}
	prepareGroups(s.watch)
	if !s.bare {
		if err := s.checkSandbox(); err != nil {
			return err
		}
	}
	if s.compileGroup, err = newGroup(compileMemory, 1024); err != nil {
		return err
	}
	s.goCache = map[string]bool{}
	s.eachCached(func(path string) { s.goCache[path] = true })

	versions := func(name string, args ...string) string {
		cmd := exec.Command(name, args...)
		cmd.Env = s.env
		out, _ := cmd.Output()
		return string(out)
	}
	if m := regexp.MustCompile(`go2cs\.release=(\S+)`).FindStringSubmatch(versions(s.image+"/tool/go2cs", "-version")); m != nil {
		s.release = m[1]
	}
	s.goVersion = strings.TrimPrefix(strings.TrimSpace(versions(s.goExe, "env", "GOVERSION")), "go")

	// A first program loads the compiler and shows that the image is complete.
	began := time.Now()
	out := &stream{}
	job := s.prepare(context.Background(), program{source: "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(\"warm\") }\n"}, out.send)
	if job == nil {
		return fmt.Errorf("the first program was not prepared: %+v", out.sent)
	}
	defer s.done(job)
	first := len(out.sent)
	if !s.runPrograms(context.Background(), job, "", out) || outcome(out.sent[first:], "cs") != outcome(out.sent[first:], "go") {
		return fmt.Errorf("the first program did not run: %+v", out.sent[first:])
	}
	if !s.bare {
		s.buildTime = prepareTime // from here on the programs are visitors'
	}
	fmt.Printf("warm after %d ms; limits by %s\n", time.Since(began).Milliseconds(), groupKind())
	return nil
}

// prepare makes the programs of a source ready to run, or finds them ready, and passes on what happens.
// It returns nil if there is nothing to run. The caller calls done when it no longer needs the job.
func (s *server) prepare(ctx context.Context, p program, send func(event)) *job {
	id := p.key()
	s.mu.Lock()
	j := s.jobs[id]
	if j == nil {
		var running context.Context
		j = &job{dir: filepath.Join(s.work, "prepared", id), twins: p.twins}
		j.more = sync.NewCond(&j.mu)
		running, j.cancel = context.WithCancel(context.Background())
		s.jobs[id] = j
		go s.carryOut(running, id, j, p)
	}
	j.users++
	s.mu.Unlock()

	stop := context.AfterFunc(ctx, func() {
		j.mu.Lock()
		defer j.mu.Unlock()
		j.more.Broadcast()
	})
	defer stop()
	j.mu.Lock()
	next := 0
	for ctx.Err() == nil && (next < len(j.events) || !j.ended) {
		if next == len(j.events) {
			j.more.Wait()
			continue
		}
		e := j.events[next]
		next++
		j.mu.Unlock()
		send(e)
		j.mu.Lock()
	}
	ready := j.ready
	j.mu.Unlock()
	if !ready || ctx.Err() != nil {
		s.done(j)
		return nil
	}
	return j
}

// done gives a job back. With nobody left waiting, an unfinished one is stopped.
func (s *server) done(j *job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j.users--
	j.used = time.Now()
	j.mu.Lock()
	ended := j.ended
	j.mu.Unlock()
	if j.users == 0 && !ended {
		j.cancel()
	}
}

func (s *server) carryOut(ctx context.Context, id string, j *job, p program) {
	send := func(e event) {
		j.mu.Lock()
		defer j.mu.Unlock()
		j.events = append(j.events, e)
		j.more.Broadcast()
	}
	work := s.build
	if p.twins {
		work = s.buildTwins
	}
	ready := work(ctx, j.dir, p.source, send)
	j.mu.Lock()
	cut := !ready && len(j.events) > 0 && strings.HasPrefix(j.events[len(j.events)-1].Text, stoppedAt)
	j.mu.Unlock()
	s.mu.Lock()
	if ctx.Err() != nil || cut {
		// Stopped half way, by the visitor or by a limit, which a busy server reaches sooner. Whoever asks next starts anew.
		delete(s.jobs, id)
		os.RemoveAll(j.dir)
	}
	s.forget()
	s.mu.Unlock()
	j.mu.Lock()
	j.ended, j.ready = true, ready
	j.more.Broadcast()
	j.mu.Unlock()
	j.cancel()
}

// forget removes the programs unused for longest beyond maxPrepared. The caller holds mu.
func (s *server) forget() {
	for len(s.jobs) > maxPrepared {
		oldest := ""
		for id, j := range s.jobs {
			if j.users == 0 && (oldest == "" || j.used.Before(s.jobs[oldest].used)) {
				oldest = id
			}
		}
		if oldest == "" {
			return
		}
		os.RemoveAll(s.jobs[oldest].dir)
		delete(s.jobs, oldest)
	}
}

// build does the work of a job: Go builds the program while go2cs converts it, then the C# compiles.
func (s *server) build(ctx context.Context, dir, source string, send func(event)) bool {
	select {
	case s.buildSlots <- struct{}{}:
		defer func() { <-s.buildSlots }()
	case <-ctx.Done():
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, s.buildTime)
	defer cancel()
	trouble := func(err error) bool { return trouble(err, dir, send) }
	os.RemoveAll(dir)
	src := filepath.Join(dir, "src")
	if err := errors.Join(os.MkdirAll(src, 0o755), os.WriteFile(filepath.Join(src, "main.go"), []byte(source), 0o644),
		os.WriteFile(filepath.Join(src, "go.mod"), []byte("module example.com/play\n\ngo 1.26\n"), 0o644)); err != nil {
		return trouble(err)
	}
	// A build is not trusted either: a source can make a compiler work without end or take all memory.
	building, err := newGroup(buildMemory, 512)
	if err != nil {
		return trouble(err)
	}
	defer building.remove()
	defer s.trimGoCache()
	step := func(in *group, at, program string, args ...string) (string, int64, bool) {
		start := time.Now()
		text, ok := s.contained(ctx, in, at, program, args...)
		for _, path := range []string{src + "/", s.image + "/"} {
			text = strings.ReplaceAll(text, path, "")
		}
		text = strings.ReplaceAll(strings.ReplaceAll(text, src, "."), s.work+"/", "")
		return strings.TrimSpace(text), time.Since(start).Milliseconds(), ok
	}

	conversion := make(chan event, 1)
	project := filepath.Join(src, "cs", "src", "example.com", "play")
	go func() {
		command := []string{filepath.Join(s.image, "tool", "go2cs"), "-recurse=nuget", "-comments", ".", "cs"}
		text, millis, ok := step(building, src, command[0], command[1:]...)
		e := event{Type: "converted", OK: ok, Text: text, Millis: millis, Command: s.commandLine(command)}
		if ok {
			e.CSharp, e.PackageInfo, e.Project = readText(project, "main.cs"), readText(project, "package_info.cs"), readText(project, "*.csproj")
			e.OK = e.CSharp != ""
		}
		conversion <- e
	}()
	goProgram := filepath.Join(dir, "goprogram")
	command := []string{s.goExe, "build", "-trimpath", "-o", goProgram, "main.go"}
	text, millis, ok := step(building, src, command[0], command[1:]...)
	if info, err := os.Stat(goProgram); ok && (err != nil || info.Size() > maxProgram) {
		text, ok = "The built program is larger than 50 MB.", false
	}
	send(event{Type: "gobuild", OK: ok, Text: strings.TrimPrefix(text, "# command-line-arguments\n"), Millis: millis,
		Command: s.commandLine(command)})
	if !ok {
		// Go's own message is the one to read. What does not build as Go is not converted.
		building.kill()
		<-conversion
		return false
	}
	converted := <-conversion
	send(converted)
	if !converted.OK {
		return false
	}

	return s.compile(ctx, project, dir, false, send)
}

// commandLine is how a command reads on the page: of the server's own folders only the last name stays.
func (s *server) commandLine(command []string) string {
	words := slices.Clone(command)
	for i, word := range words {
		if strings.HasPrefix(word, s.image+"/") || strings.HasPrefix(word, s.work+"/") {
			words[i] = filepath.Base(word)
		}
	}
	return strings.Join(words, " ")
}

func trouble(err error, dir string, send func(event)) bool {
	send(event{Type: "failed", Error: "The playground has a problem: " + strings.ReplaceAll(err.Error(), dir, "")})
	return false
}

// buildTwins compiles the C# of the plain job once more, with async twins.
func (s *server) buildTwins(ctx context.Context, dir, source string, send func(event)) bool {
	plain := s.prepare(ctx, program{source: source}, func(e event) {
		// How the plain program compiled matters here only if it did not.
		if e.Type != "built" || !e.OK {
			send(e)
		}
	})
	if plain == nil {
		return false
	}
	defer s.done(plain)
	select {
	case s.buildSlots <- struct{}{}:
		defer func() { <-s.buildSlots }()
	case <-ctx.Done():
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, s.buildTime)
	defer cancel()
	os.RemoveAll(dir)
	if err := errors.Join(os.MkdirAll(dir, 0o755), os.Link(filepath.Join(plain.dir, "goprogram"), filepath.Join(dir, "goprogram"))); err != nil {
		return trouble(err, dir, send)
	}
	return s.compile(ctx, filepath.Join(plain.dir, "src", "cs", "src", "example.com", "play"), dir, true, send)
}

const maxGenerated = 512 << 10 // what the page is sent of the generated code

// compile compiles a converted project to dir/play.dll. The caller holds the build slot.
func (s *server) compile(ctx context.Context, project, dir string, twins bool, send func(event)) bool {
	generated := filepath.Join(project, "generated")
	os.RemoveAll(generated)
	inputs, err := s.writeCompilerInput(project, twins)
	if err = errors.Join(err, os.Mkdir(generated, 0o755)); err != nil {
		return trouble(err, dir, send)
	}
	command := []string{filepath.Join(s.image, "dotnet/dotnet"), s.compiler, "/noconfig", "/nologo",
		"/shared:go2cs-playground", "/keepalive:86400", "@play.rsp"}
	start := time.Now()
	text, ok := s.contained(ctx, s.compileGroup, project, command[0], command[1:]...)
	if ctx.Err() != nil {
		// The compiler was killed with its group. A process started in a group that was once killed dies at
		// once, so the next compiler needs a new one.
		s.compileGroup.remove()
		var err error
		if s.compileGroup, err = newGroup(compileMemory, 1024); err != nil {
			return trouble(err, dir, send)
		}
	}
	e := event{Type: "built", OK: ok, Text: strings.TrimSpace(strings.ReplaceAll(text, project+"/", "")), Millis: time.Since(start).Milliseconds(),
		Command: s.commandLine(command), Inputs: inputs}
	if ok {
		if err := os.Rename(filepath.Join(project, "play.dll"), filepath.Join(dir, "play.dll")); err != nil {
			return trouble(err, dir, send)
		}
		room := maxGenerated
		filepath.WalkDir(generated, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if room -= len(data); err != nil || room < 0 {
				return filepath.SkipAll
			}
			name, _ := filepath.Rel(generated, path)
			text := strings.NewReplacer("\ufeff", "", "\r\n", "\n", project+"/", "").Replace(string(data)) // #line names the file with its folder
			e.Generated = append(e.Generated, file{name, text})
			return nil
		})
	}
	os.RemoveAll(generated)
	send(e)
	return ok
}

// contained runs a program in a control group. When the time is up or nobody waits any more, everything in
// the group ends, not only the program itself: compilers start others.
func (s *server) contained(ctx context.Context, in *group, dir, program string, args ...string) (string, bool) {
	cmd := exec.Command(program, args...)
	cmd.Dir = dir
	out := &limited{room: 32 << 10}
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	env, started, err := in.enter(s.env, cmd.SysProcAttr)
	if err != nil {
		return err.Error(), false
	}
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return err.Error(), false
	}
	started(cmd.Process.Pid, false)
	stop := context.AfterFunc(ctx, in.kill)
	defer stop()
	err = cmd.Wait()
	over := in.overLimit()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return fmt.Sprintf(stoppedAt+" after %d seconds: this program takes too long to build.", int(s.buildTime.Seconds())), false
	case ctx.Err() != nil:
		return stoppedAt + ".", false
	case over != "":
		return stoppedAt + ": this program takes too much memory to build.", false
	}
	// The compiler server keeps the pipes open that its first client gave it, and that is no failure.
	return out.String(), err == nil || errors.Is(err, exec.ErrWaitDelay)
}

func (s *server) eachCached(visit func(path string)) {
	folders, _ := os.ReadDir(filepath.Join(s.image, "cache", "go-build"))
	for _, folder := range folders {
		if len(folder.Name()) != 2 {
			continue
		}
		path := filepath.Join(s.image, "cache", "go-build", folder.Name())
		files, _ := os.ReadDir(path)
		for _, file := range files {
			visit(filepath.Join(path, file.Name()))
		}
	}
}

// trimGoCache removes what a visitor's build added: on a host whose disk is memory it would add up.
func (s *server) trimGoCache() {
	s.eachCached(func(path string) {
		if !s.goCache[path] {
			os.Remove(path)
		}
	})
}

func readText(dir, pattern string) string {
	files, _ := filepath.Glob(filepath.Join(dir, pattern))
	if len(files) != 1 {
		return ""
	}
	data, _ := os.ReadFile(files[0])
	return strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n")
}

var twinsSwitch = regexp.MustCompile(`(?m)^build_property\.GoTwins =[^\r\n]*`)

var packageOption = regexp.MustCompile(`^/reference:.*/packages/(go\.[^/]+)/[^/]+/`)

// readCompilerOptions reads the recorded command line and, from the same build, which package needs which.
func (s *server) readCompilerOptions() error {
	recorded, err := os.ReadFile(filepath.Join(s.image, "csc.rsp"))
	if err != nil {
		return err
	}
	s.references, s.needs = map[string]string{}, map[string][]string{}
	for _, option := range strings.Fields(string(recorded)) {
		if m := packageOption.FindStringSubmatch(option); m != nil {
			s.references[strings.ToLower(m[1])] = option
		} else {
			s.options = append(s.options, option)
		}
	}
	for _, option := range s.options {
		if name, ok := strings.CutPrefix(option, "/analyzerconfig:"); ok && strings.HasSuffix(name, ".GeneratedMSBuildEditorConfig.editorconfig") {
			config, err := os.ReadFile(name)
			twins := twinsSwitch.ReplaceAll(config, []byte("build_property.GoTwins = true"))
			if err = errors.Join(err, os.WriteFile(filepath.Join(s.work, "twins.editorconfig"), twins, 0o644)); err != nil || !twinsSwitch.Match(config) {
				return fmt.Errorf("the image cannot build async twins: %v", err)
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(s.image, "project.assets.json"))
	if err != nil {
		return err
	}
	var assets struct {
		Targets map[string]map[string]struct{ Dependencies map[string]string }
	}
	if err := json.Unmarshal(data, &assets); err != nil {
		return err
	}
	for _, target := range assets.Targets {
		for id, p := range target {
			name, _, _ := strings.Cut(strings.ToLower(id), "/")
			for need := range p.Dependencies {
				s.needs[name] = append(s.needs[name], strings.ToLower(need))
			}
		}
	}
	if len(s.references) == 0 || len(s.needs) == 0 {
		return errors.New("the image records no go.* packages")
	}
	return nil
}

// writeCompilerInput writes what MSBuild would make of the project: the global usings, and a command line with
// the packages the program needs and no others. A package too many is not harmless: with go/ast referenced, a
// namespace go.go exists, and in the program's own namespace go.example.com it hides go.image.
// It returns what the compiler is given, in words.
func (s *server) writeCompilerInput(project string, twins bool) (string, error) {
	var p struct {
		Usings []struct {
			Include string `xml:",attr"`
			Alias   string `xml:",attr"`
			Static  string `xml:",attr"`
		} `xml:"ItemGroup>Using"`
		Packages []struct {
			Include string `xml:",attr"`
		} `xml:"ItemGroup>PackageReference"`
	}
	if err := xml.Unmarshal([]byte(readText(project, "*.csproj")), &p); err != nil {
		return "", err
	}
	var usings strings.Builder
	for _, u := range p.Usings {
		switch {
		case u.Alias != "":
			fmt.Fprintf(&usings, "global using %s = %s;\n", u.Alias, u.Include)
		case strings.EqualFold(u.Static, "true"):
			fmt.Fprintf(&usings, "global using static %s;\n", u.Include)
		default:
			fmt.Fprintf(&usings, "global using %s;\n", u.Include)
		}
	}
	options := append(slices.Clone(s.options), "/generatedfilesout:generated")
	if twins {
		// What GoTwinsFor sets in a build (go.lib.twins.targets): the generator's switch, and the entry point it writes.
		for i, option := range options {
			if strings.HasSuffix(option, ".GeneratedMSBuildEditorConfig.editorconfig") {
				options[i] = "/analyzerconfig:" + filepath.Join(s.work, "twins.editorconfig")
			}
		}
		options = append(options, "/main:go.GoTwinEntry")
	}
	seen, packages := map[string]bool{}, 0
	var need func(name string)
	need = func(name string) {
		name = strings.ToLower(name)
		if seen[name] {
			return
		}
		seen[name] = true
		if option := s.references[name]; option != "" {
			options = append(options, option)
			packages++
		}
		for _, other := range s.needs[name] {
			need(other)
		}
	}
	for _, reference := range p.Packages {
		need(reference.Include)
	}
	// package_info.cs comes first, as in the project: the order of the module initializers depends on it.
	files, err := filepath.Glob(filepath.Join(project, "*.cs"))
	if err != nil {
		return "", err
	}
	sources := []string{"package_info.cs"}
	for _, file := range files {
		if name := filepath.Base(file); name != "package_info.cs" && name != "Usings.g.cs" {
			sources = append(sources, name)
		}
	}
	sources = append(sources, "Usings.g.cs")
	options = append(options, sources...)
	inputs := fmt.Sprintf("%s and %d go.* packages", strings.Join(sources, ", "), packages)
	return inputs, errors.Join(os.WriteFile(filepath.Join(project, "Usings.g.cs"), []byte(usings.String()), 0o644),
		os.WriteFile(filepath.Join(project, "play.rsp"), []byte(strings.Join(options, "\n")), 0o644))
}
