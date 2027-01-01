// main.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

// playground is a PROTOTYPE of a web playground for go2cs. A visitor picks or writes one Go file; the server
// answers with the C# go2cs writes for it, and runs both programs at the same time. It runs on Linux.
//
//	./image.sh <folder> <go2cs version>    once: the tool, its Go, the packages, the compiler command
//	./playground -image <folder>           then: http://127.0.0.1:8080
//
// There are two steps, as in the Tour of go2cs. PREPARE builds the Go, converts it and compiles the C#; the
// page asks for it as soon as an example loads. RUN starts both programs, and prepares first if that is
// still to do. Each is one request whose answer is a stream of events, one JSON object a line, because a
// host that bills by the request gives a server no processor time between requests.
//
// Both send the source, not an id: the next request may reach another instance. What an instance already
// has for a source it uses again (prepare.go); a finished run is saved and played back (saved.go).
//
// limits.go keeps the bill bounded, and sandbox.go keeps programs in.
package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"go/format"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var web embed.FS

const maxSource = 64 << 10

// event is one line of an answer. Type says which fields count:
//
//	gobuild    Go built the program or did not (OK, Text, Millis)
//	converted  go2cs wrote the C# or did not (OK, Text, Millis, CSharp, PackageInfo, Project)
//	built      the C# compiled or did not (OK, Text, Millis, Generated)
//	out        a program wrote (Side "go" or "cs", Kind "stdout" or "stderr", Text, At)
//	exit       a program ended (Side, Code, Note when a limit ended it, At)
//	failed     the request ends here (Error)
//	saved      what follows is the record of an earlier run
type event struct {
	Type        string `json:"type"`
	OK          bool   `json:"ok,omitempty"`
	Side        string `json:"side,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Text        string `json:"text,omitempty"`
	At          int64  `json:"at,omitempty"` // milliseconds after the start of the run
	Code        int    `json:"code,omitempty"`
	Note        string `json:"note,omitempty"`
	Error       string `json:"error,omitempty"`
	Millis      int64  `json:"millis,omitempty"`
	PeakMB      int64  `json:"peakMB,omitempty"`
	Command     string `json:"command,omitempty"` // what was run, without the server's folders
	Inputs      string `json:"inputs,omitempty"`  // what the C# compiler was given
	CSharp      string `json:"csharp,omitempty"`
	PackageInfo string `json:"packageInfo,omitempty"`
	Project     string `json:"project,omitempty"`
	Generated   []file `json:"generated,omitempty"`
}

// file is one that go2cs-gen, go2cs's source generator, wrote during the compilation.
type file struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

// program is what a visitor sends. Twins asks for async twins (docs/AsyncTwins.md): the C# is the same, but it is
// built with a second, waiting form of its functions, and its goroutines share a few threads.
type program struct {
	source string
	twins  bool
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == sandboxArg {
		sandboxMain()
	}
	if len(os.Args) == 5 && os.Args[1] == probeArg {
		probe(os.Args[2], os.Args[3], os.Args[4])
		return
	}
	image := flag.String("image", "", "folder image.sh made")
	work := flag.String("work", filepath.Join(os.TempDir(), "go2cs-playground"), "folder for what is prepared and saved")
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	record := flag.String("record", "", "run the examples in this folder, write their records into the image, and end")
	daily := flag.Duration("daily", 30000*time.Second, "time a day (UTC) in which the server may be busy")
	visitor := flag.Duration("visitor", 5*time.Minute, "work done for one visitor in an hour")
	proxy := flag.Bool("proxy", false, "the visitor's address is the last one in X-Forwarded-For, as on Cloud Run")
	watch := flag.Bool("watch", false, "hold the limits by watching the processes, as where the server may make no control groups")
	page := flag.String("page", "", "address of the page if another host has it, such as https://play.go2cs.net: this server then only answers it")
	count := flag.String("count", "", "where the day's work of all servers is summed: a file, or firestore:<collection> (default: this server alone)")
	flag.Parse()
	if port := os.Getenv("PORT"); port != "" { // as Cloud Run gives it
		*addr = "0.0.0.0:" + port
	}
	began := time.Now()
	sum, err := openStore(*count)
	if err != nil {
		log.Fatal("-count: ", err)
	}
	s := &server{image: *image, work: *work, watch: *watch, limits: newLimits(*daily, *visitor, *proxy, sum), bare: *record != ""}
	if err := s.start(); err != nil {
		log.Fatal(err)
	}
	if *record != "" {
		if err := s.record(*record); err != nil {
			log.Fatal(err)
		}
		return
	}
	s.limits.started(time.Since(began))
	handler, err := s.routes(*page)
	if err != nil {
		log.Fatal("-page: ", err)
	}
	log.Printf("listening on http://%s", *addr)
	server := http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: time.Minute}
	go s.limits.keepSharing()
	end := make(chan os.Signal, 1)
	signal.Notify(end, syscall.SIGTERM, os.Interrupt)
	go func() {
		<-end
		// The host gives a server ten seconds to end. What it worked must be in the sum by then.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		s.limits.share(0)
		s.compileGroup.remove()
		os.Exit(0)
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	select {} // the function above ends the program
}

// routes is what this server answers. Without a page of its own on another host it gives out the page as well.
func (s *server) routes(page string) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("POST /api/format", s.format)
	mux.HandleFunc("POST /api/prepare", s.guarded(s.servePrepare))
	mux.HandleFunc("POST /api/run", s.guarded(s.serveRun))
	// A page of another site must not spend this one's budget through its visitors.
	guard := http.NewCrossOriginProtection()
	if page == "" {
		assets, _ := fs.Sub(web, "web")
		mux.Handle("GET /", http.FileServerFS(assets))
		mux.Handle("GET /examples/", http.StripPrefix("/examples/", http.FileServer(http.Dir(filepath.Join(s.image, "examples")))))
		return guard.Handler(s.limits.metered(mux)), nil
	}
	if err := guard.AddTrustedOrigin(page); err != nil {
		return nil, err
	}
	mux.Handle("GET /{$}", http.RedirectHandler(page, http.StatusFound))
	next := guard.Handler(s.limits.metered(mux))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", page) // lets the page, and no other, read the answers
		next.ServeHTTP(w, r)
	}), nil
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"open": s.limits.open(), "release": s.release, "go": s.goVersion})
}

// format is gofmt, in this process: it only parses.
func (s *server) format(w http.ResponseWriter, r *http.Request) {
	source, err := readSource(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	formatted, err := format.Source([]byte(source))
	if err != nil {
		http.Error(w, "main.go:"+err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(formatted)
}

func readSource(w http.ResponseWriter, r *http.Request) (string, error) {
	var b bytes.Buffer
	if _, err := b.ReadFrom(http.MaxBytesReader(w, r.Body, maxSource)); err != nil {
		return "", errors.New("The program is larger than 64 KB.")
	}
	return strings.ReplaceAll(b.String(), "\r\n", "\n"), nil
}

// stream sends events as they come. Several programs write to it at once.
type stream struct {
	mu   sync.Mutex
	w    http.ResponseWriter
	sent []event
}

func (s *stream) send(e event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, e)
	if s.w != nil {
		json.NewEncoder(s.w).Encode(e)
		http.NewResponseController(s.w).Flush()
	}
}

// guarded reads the source and answers from a saved run, or passes the request on if the limits let it.
func (s *server) guarded(next func(ctx context.Context, r *http.Request, p program, out *stream)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		source, err := readSource(w, r)
		p := program{source, r.URL.Query().Get("twins") == "1"}
		out := &stream{w: w}
		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Accel-Buffering", "no")
		if err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			out.send(event{Type: "failed", Error: err.Error()})
			return
		}
		if saved, ok := s.saved(p); ok {
			out.send(event{Type: "saved"})
			for _, e := range saved.Prepare {
				out.send(e)
			}
			if r.URL.Path == "/api/run" {
				for _, e := range saved.Run {
					out.send(e)
				}
			}
			return
		}
		leave, refusal := s.limits.enter(r)
		if refusal != "" {
			w.WriteHeader(http.StatusTooManyRequests)
			out.send(event{Type: "failed", Error: refusal})
			return
		}
		defer leave()
		next(r.Context(), r, p, out)
	}
}

func (s *server) servePrepare(ctx context.Context, r *http.Request, p program, out *stream) {
	if job := s.prepare(ctx, p, out.send); job != nil {
		s.done(job)
	}
}

func (s *server) serveRun(ctx context.Context, r *http.Request, p program, out *stream) {
	side := r.URL.Query().Get("side") // "go", "cs", or both
	job := s.prepare(ctx, p, out.send)
	if job == nil {
		return
	}
	defer s.done(job)
	prepared := len(out.sent)
	if !s.runPrograms(ctx, job, side, out) {
		return
	}
	if side == "" {
		s.save(p, record{Prepare: out.sent[:prepared], Run: out.sent[prepared:]})
	}
}

// runPrograms starts both programs at once and reports whether both ended by themselves.
func (s *server) runPrograms(ctx context.Context, job *job, side string, out *stream) bool {
	select {
	case s.runSlots <- struct{}{}:
		defer func() { <-s.runSlots }()
	case <-ctx.Done():
		return false
	}
	// Both sides see the processors this server may use, which is less than the machine has.
	processors := strconv.Itoa(runtime.GOMAXPROCS(0))
	env := []string{"GOMAXPROCS=" + processors, "DOTNET_PROCESSOR_COUNT=" + processors}
	if job.twins {
		env = append(env, "GO2CS_MN=1")
	}
	boxes := map[string]sandbox{
		"go": {program: filepath.Join(job.dir, "goprogram"), args: []string{"/play/program"}, env: env[:1]},
		"cs": {program: filepath.Join(job.dir, "play.dll"), image: s.image, args: []string{"/dotnet/dotnet", "exec", "/app/play.dll"}, env: env},
	}
	if s.bare {
		boxes = map[string]sandbox{
			"go": {bare: true, args: []string{boxes["go"].program}, env: env[:1]},
			"cs": {bare: true, args: []string{s.image + "/dotnet/dotnet", "exec", s.image + "/app/play.dll"}, env: append(env, dotnetSettings...)},
		}
		if data, err := os.ReadFile(filepath.Join(job.dir, "play.dll")); err != nil || os.WriteFile(s.image+"/app/play.dll", data, 0o644) != nil {
			return false
		}
	}
	start := time.Now()
	complete := true
	var mu sync.Mutex
	var both sync.WaitGroup
	for name, box := range boxes {
		if side != "" && side != name {
			continue
		}
		both.Go(func() {
			end := sandboxed(ctx, box, s.runTime, func(kind, text string) {
				out.send(event{Type: "out", Side: name, Kind: kind, Text: text, At: time.Since(start).Milliseconds()})
			})
			out.send(event{Type: "exit", Side: name, Code: end.code, Note: end.note, At: time.Since(start).Milliseconds(), PeakMB: end.peak >> 20})
			mu.Lock()
			defer mu.Unlock()
			complete = complete && end.note == ""
		})
	}
	both.Wait()
	return complete && ctx.Err() == nil
}
