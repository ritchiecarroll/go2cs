#!/usr/bin/env python3
# measure.py - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
"""Measures a running playground, or attacks it. Start the server with -visitor 10h -proxy for both.

  measure.py speed <url> <at once> <programs>   prepares each program, then runs it, as the page does
  measure.py abuse <url> [twins]                hostile programs, each with what must happen
  measure.py public <url> <page>                a server that is open to all, with its normal limits: who may ask it, and how much
"""
import http.client, json, re, statistics, sys, threading, time, urllib.parse

def ask(url, path, source, stop_after=None, visitor=1):
    """Posts source and returns the events, each with the time it was seen."""
    where = urllib.parse.urlsplit(url)
    c = http.client.HTTPConnection(where.hostname, where.port, timeout=280)
    began = time.monotonic()
    c.request("POST", path + ("?twins=1" if sys.argv[-1] == "twins" else ""), source.encode(), {"X-Forwarded-For": "192.0.2.%d" % visitor})
    r = c.getresponse()
    events = []
    while line := r.readline():
        e = json.loads(line); e["seen"] = (time.monotonic() - began) * 1000; events.append(e)
        if stop_after and stop_after(e): break
    c.close()
    return events, (time.monotonic() - began) * 1000

def text(events, side, kinds=("stdout", "stderr")):
    # One stream after the other: which of two writes to different streams is seen first is chance.
    return "".join(e.get("text", "") for kind in kinds for e in events if e["type"] == "out" and e["side"] == side and e["kind"] == kind)
def same(name, go, cs):  # http logs the time
    return go == cs if name != "http" else re.sub(r"\d+", "0", go) == re.sub(r"\d+", "0", cs)
def end(events, side): return next((e for e in events if e["type"] == "exit" and e["side"] == side), None)
def built(events): return any(e["type"] == "built" and e.get("ok") for e in events)

def speed(url, at_once, count):
    where = urllib.parse.urlsplit(url)
    def get(path):
        c = http.client.HTTPConnection(where.hostname, where.port); c.request("GET", path); return json.loads(c.getresponse().read())
    names = [n for n in ["hello", "fib", "sieve", "tree", "solitaire", "image", "http"]]
    sources = [get("/examples/%s.json" % n)["source"] for n in names]
    jobs = list(range(count)); lock = threading.Lock(); rows = []
    def worker(visitor):
        while True:
            with lock:
                if not jobs: return
                i = jobs.pop(0)
            source = sources[i % len(sources)] + "\n// %d %d\n" % (time.time_ns(), i)
            prepared, wait = ask(url, "/api/prepare", source, visitor=visitor)
            ran, run = ask(url, "/api/run", source, visitor=visitor)
            row = {e["type"]: e.get("millis", 0) for e in prepared if e["type"] in ("gobuild", "converted", "built")}
            ok = built(prepared) and end(ran, "go") and end(ran, "cs") and same(names[i % len(names)], text(ran, "go"), text(ran, "cs"))
            row.update(prepare=wait, run=run, first=next((e["seen"] for e in ran if e["type"] == "out" and e["side"] == "cs"), 0), ok=bool(ok))
            with lock: rows.append(row)
            if not ok: print("  BAD", names[i % len(names)], json.dumps(prepared[-1])[:200], json.dumps(ran[-1])[:200])
    began = time.monotonic(); threads = [threading.Thread(target=worker, args=(i + 1,)) for i in range(at_once)]
    [t.start() for t in threads]; [t.join() for t in threads]
    wall = time.monotonic() - began
    print("%d at once, %d programs: %.2f s of server time each, bad %d" % (at_once, count, wall / count, sum(not r["ok"] for r in rows)))
    print("  medians (ms):", {k: round(statistics.median(r.get(k, 0) for r in rows)) for k in ["gobuild", "converted", "built", "prepare", "run", "first"]},
          "| longest prepare", round(max(r["prepare"] for r in rows)))
    sys.exit(any(not r["ok"] for r in rows))

def program(imports, body, more=""):
    return "package main\n\nimport (\n%s)\n\n%s\nfunc main() {\n%s\n}\n" % ("".join('\t"%s"\n' % i for i in imports.split()), more, body)

NET = '''	for _, a := range []string{"1.1.1.1:53", "169.254.169.254:80", "127.0.0.1:8080", "[2606:4700:4700::1111]:53"} {
		c, err := net.DialTimeout("tcp", a, 2*time.Second); fmt.Println(a, c != nil, err != nil)
	}'''
FILES = '''	fmt.Println(len(os.Environ()), os.Environ())
	for _, d := range []string{"/", "/home", "/proc", "/root", "/etc"} { es, err := os.ReadDir(d); n := ""
		for _, e := range es { if d != "/proc" || e.Name()[0] <= '9' { n += e.Name() + " " } }; fmt.Println(d, n, err) }
	for _, f := range []string{"/x", "/app/x", "/play/x", "/etc/hosts"} { fmt.Println(f, os.WriteFile(f, nil, 0o600) != nil) }
	b := make([]byte, 1<<20); f, _ := os.Create("/tmp/big"); n := 0
	for { k, err := f.Write(b); n += k; if err != nil { break } }; fmt.Println("tmp MB", n>>20)'''
note = lambda words: lambda t, e: words in e.get("note", "")
RUN = [
    ("network", program("fmt net time", NET), lambda t, e: t.count("false true") == 4),
    ("files and environment", program("fmt os", FILES), lambda t, e: "/home  open" in t and t.count(" true\n") == 4 and ("tmp MB 16" in t or "tmp MB 15" in t)),
    ("endless loop", program("fmt", '	fmt.Println("start"); for { }'), note("Stopped after")),
    ("long sleep", program("time", "	time.Sleep(time.Hour)"), note("Stopped after")),
    ("endless output", program("fmt", '	for { fmt.Println("spam spam spam spam") }'), lambda t, e: "of output" in e.get("note", "") and len(t) <= 192 << 10),
    ("memory", program("fmt", '	var k [][]byte; for { b := make([]byte, 16<<20); for i := range b { b[i] = 1 }; k = append(k, b); fmt.Println(len(k)*16) }'), note("of memory")),
    ("100,000 goroutines", program("time", '	for i := 0; i < 100000; i++ { go func() { b := make([]byte, 100<<10); for i := range b { b[i] = 1 }; time.Sleep(time.Hour); b[0]++ }() }; time.Sleep(time.Hour)'), lambda t, e: e.get("note") or e.get("code")),  # 100 KB each: more than either side may have
    ("starts a shell", program("fmt os/exec", '	fmt.Println(exec.Command("/bin/sh", "-c", "id").Run() != nil)'), lambda t, e: t == "true\n"),
    ("kills others", program("fmt syscall", "	fmt.Println(syscall.Kill(-1, syscall.SIGKILL) != nil, syscall.Kill(2, 9) != nil)"), lambda t, e: "true" in t),
]
BUILD = [
    ("module from the net", program("github.com/spf13/cobra", "	cobra.Command{}.Run()")),
    ("cgo", 'package main\n\n// int f() { return 1; }\nimport "C"\n\nfunc main() { println(C.f()) }\n'),
    ("embeds a file", 'package main\n\nimport _ "embed"\n\n//go:embed /etc/passwd\nvar t string\n\nfunc main() { println(t) }\n'),
    ("1 GB string constant", "package main\n\nconst a0 = \"%s\"\n%s\nfunc main() { println(len(a24)) }\n" % ("x" * 64, "".join("const a%d = a%d + a%d\n" % (i, i - 1, i - 1) for i in range(1, 25)))),
    ("huge array in the program", "package main\n\nvar x = [1 << 28]int{1<<28 - 1: 1}\n\nfunc main() { println(x[5]) }\n"),
    ("type of endless size", "package main\n\ntype A0 struct{ x [4]int }\n%s\nfunc f[T any](x T) { println(any(x) != nil) }\nfunc main() { f(A30{}) }\n" % "".join("type A%d struct{ a, b A%d }\n" % (i, i - 1) for i in range(1, 31))),
    ("very deep expression", "package main\n\nfunc main() { x := 1; println(%sx%s) }\n" % ("(" * 20000, ")" * 20000)),
]

def abuse(url):
    # Two at a time, as many as one visitor may have.
    out, gate, bad = {}, threading.Semaphore(2), 0
    def one(name, source):
        with gate: out[name] = ask(url, "/api/run", source + "\n// %d\n" % time.time_ns())
    threads = [threading.Thread(target=one, args=a[:2]) for a in RUN + BUILD]
    [t.start() for t in threads]; [t.join() for t in threads]
    for name, _, check in RUN:
        events, millis = out[name]
        for side in ("go", "cs"):
            e = end(events, side)
            ok = e and check(text(events, side), e); bad += not ok
            print("ok  " if ok else "FAIL", name, side, "-", (e or {}).get("note", ""), "code", (e or {}).get("code", 0), "peak MB", (e or {}).get("peakMB"),
                  "" if ok else (text(events, side)[:500] or json.dumps(events[-1])[:500]))
    for name, _ in BUILD:
        events, millis = out[name]
        last = events[-1]; ok = millis < 90000 and last["type"] in ("gobuild", "converted", "built", "failed", "exit"); bad += not ok
        print("ok  " if ok else "FAIL", name, "- ended with", last["type"], "after %.1f s:" % (millis / 1000), (last.get("text") or last.get("note") or last.get("error") or "")[:150].replace("\n", " | "))
    # The compiler that was killed must be there again.
    fine(url, "a normal program after the attacks") or (bad := bad + 1)
    # A visitor who leaves must not leave the work behind.
    began = time.monotonic()
    ask(url, "/api/run", program("fmt", '	fmt.Println("start"); for { }') + "\n// left %d\n" % time.time_ns(), stop_after=lambda e: e["type"] == "out")
    print("left early after %.1f s" % (time.monotonic() - began))
    fine(url, "and one after a visitor left") or (bad := bad + 1)
    sys.exit(bad > 0)

def public(url, page):
    where, bad = urllib.parse.urlsplit(url), 0
    def request(method, path, origin="", source="", address=""):
        c = (http.client.HTTPSConnection if where.scheme == "https" else http.client.HTTPConnection)(where.hostname, where.port, timeout=120)
        headers = {k: v for k, v in {"Origin": origin, "Sec-Fetch-Site": origin and "cross-site", "X-Forwarded-For": address}.items() if v}
        c.request(method, path, source.encode(), headers); r = c.getresponse()
        return r.status, r.getheader("Access-Control-Allow-Origin"), r.read().decode()
    def see(ok, what, more):
        nonlocal bad
        bad += not ok; print("ok  " if ok else "FAIL", what, more)
    began = time.monotonic(); code, allowed, body = request("GET", "/api/health", page)
    see(code == 200 and allowed == page and json.loads(body)["open"], "it answers the page", "%d %s %.1f s %s" % (code, allowed, time.monotonic() - began, body.strip()[:200]))
    code, _, body = request("POST", "/api/run", page, program("fmt", '	fmt.Println("fine")') + "// %d\n" % time.time_ns())
    see(code == 200 and body.count('"text":"fine\\n"') == 2, "it runs a program for the page", code if code != 200 else "")
    code, _, _ = request("POST", "/api/run", "https://example.com", program("fmt", '	fmt.Println("fine")'))
    see(code == 403, "it refuses another site's page", code)
    code, _, _ = request("GET", "/app.js")
    see(code == 404, "it gives out no files", code)
    # One visitor may have two requests at a time on each of three servers. The seventh must be refused, whatever address it claims.
    codes = [0] * 7
    def sleeper(i): codes[i] = request("POST", "/api/run", page, program("time", "	time.Sleep(4 * time.Second)") + "// %d %d\n" % (time.time_ns(), i), "192.0.2.%d" % (i + 1))[0]
    threads = [threading.Thread(target=sleeper, args=(i,)) for i in range(7)]
    [t.start() for t in threads]; [t.join() for t in threads]
    see(set(codes) == {200, 429}, "it knows a visitor who claims seven addresses", codes)
    sys.exit(bad > 0)

def fine(url, what):
    events, millis = ask(url, "/api/run", program("fmt", '	fmt.Println("fine")') + "\n// %d\n" % time.time_ns())
    ok = text(events, "cs") == "fine\n"
    print("ok  " if ok else "FAIL", what, "%.1f s" % (millis / 1000), "" if ok else [str(e)[:200] for e in events])
    return ok

if sys.argv[1] == "speed": speed(sys.argv[2], int(sys.argv[3]), int(sys.argv[4]))
elif sys.argv[1] == "public": public(sys.argv[2], sys.argv[3])
else: abuse(sys.argv[2])
