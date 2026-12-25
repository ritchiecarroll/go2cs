package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const cfg = `{"admin":{"disabled":true,"config":{"persist":false}},
"logging":{"logs":{"default":{"level":"ERROR"}}},
"apps":{"http":{"grace_period":"2s","servers":{
"one":{"listen":["localhost:%[1]d"],"automatic_https":{"disable":true},"routes":[
 {"handle":[{"handler":"headers","response":{"set":{"X-Site":["one"],"X-Q":["{http.request.uri.query.q}"]},"delete":["Server"]}}]},
 {"handle":[{"handler":"encode","encodings":{"gzip":{},"zstd":{}},"prefer":["zstd","gzip"],"minimum_length":256}]},
 {"match":[{"path":["/old/*"]}],"handle":[{"handler":"static_response","status_code":302,"headers":{"Location":["/new{http.request.uri.path}?{http.request.uri.query}"]}}],"terminal":true},
 {"match":[{"path":["/rw/*"]}],"handle":[{"handler":"rewrite","strip_path_prefix":"/rw"}]},
 {"match":[{"path":["/sub/*"]}],"handle":[{"handler":"rewrite","uri_substring":[{"find":"/sub/","replace":"/dir/"}]}]},
 {"match":[{"path":["/api/*"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"localhost:%[3]d"}],"flush_interval":-1,"headers":{"request":{"set":{"X-Up":["yes"]},"add":{"X-Real":["{http.request.remote.host}"]}},"response":{"set":{"X-Down":["{http.reverse_proxy.status_code}"]}}}}],"terminal":true},
 {"match":[{"path":["/dead/*"]}],"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"localhost:%[5]d"}]}],"terminal":true},
 {"match":[{"method":["DELETE","PATCH"],"path":["/m/*"]}],"handle":[{"handler":"static_response","status_code":200,"body":"method {http.request.method} {http.request.uri.path.1}"}],"terminal":true},
 {"match":[{"header":{"X-Kind":["a*","b"]}}],"handle":[{"handler":"static_response","body":"kind {http.request.header.X-Kind}"}],"terminal":true},
 {"match":[{"query":{"k":["1","2"]},"not":[{"path":["*.txt"]}]}],"handle":[{"handler":"static_response","status_code":203,"body":"query {http.request.uri.query.k}"}],"terminal":true},
 {"match":[{"path_regexp":{"name":"r","pattern":"^/id/([0-9]+)/(\\w+)$"}}],"handle":[{"handler":"static_response","body":"id={http.regexp.r.1} n={http.regexp.r.2}"}],"terminal":true},
 {"match":[{"path":["/boom"]}],"handle":[{"handler":"error","error":"boom","status_code":418}]},
 {"match":[{"expression":"{http.request.uri.path}.startsWith('/cel') && {http.request.method} == 'GET'"}],"handle":[{"handler":"static_response","body":"cel"}],"terminal":true},
 {"handle":[{"handler":"file_server","root":"%[4]s","browse":{},"index_names":["index.html"],"hide":["hidden*"]}]}
],"errors":{"routes":[{"match":[{"expression":"{http.error.status_code} == 404"}],"handle":[{"handler":"static_response","status_code":404,"headers":{"X-Err":["{http.error.status_text}"]},"body":"no such page: {http.request.orig_uri.path}\n"}],"terminal":true},
 {"handle":[{"handler":"static_response","status_code":"{http.error.status_code}","body":"err {http.error.status_code} {http.error.status_text}"}]}]}},
"two":{"listen":["localhost:%[2]d"],"automatic_https":{"disable":true},"routes":[
 {"match":[{"host":["a.test"]}],"handle":[{"handler":"static_response","body":"A {http.request.host}"}],"terminal":true},
 {"match":[{"host":["*.b.test"]}],"handle":[{"handler":"subroute","routes":[{"handle":[{"handler":"vars","v":"{http.request.host.labels.2}"},{"handler":"static_response","body":"B {http.vars.v}"}]}]}],"terminal":true},
 {"handle":[{"handler":"reverse_proxy","upstreams":[{"dial":"localhost:%[3]d"}]}]}
]}}}}}`

const deadPort = 18098 // nothing listens here

type reply struct{ status, head, body string }

func get(port int, raw string) reply {
	c, err := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", port), 3*time.Second)
	if err != nil {
		return reply{status: "dial"}
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(25 * time.Second))
	if strings.HasPrefix(raw, "BAD") {
		c.SetDeadline(time.Now().Add(2 * time.Second))
	}
	go io.WriteString(c, raw)
	method, _, _ := strings.Cut(raw, " ")
	r := bufio.NewReader(c)
	req := &http.Request{Method: method}
	resp, err := http.ReadResponse(r, req)
	if err != nil {
		return reply{status: norm("read "+err.Error(), port)}
	}
	inter := ""
	for resp.StatusCode == 100 {
		inter = "100;"
		if resp, err = http.ReadResponse(r, req); err != nil {
			return reply{status: "read2 " + err.Error()}
		}
	}
	if resp.StatusCode == 101 {
		c.SetDeadline(time.Now().Add(2 * time.Second))
		b := make([]byte, 5)
		io.WriteString(c, "hello")
		_, err := io.ReadFull(r, b)
		return reply{inter + resp.Status, headers(resp, port), fmt.Sprintf("%q %v", b, err)}
	}
	b, err := io.ReadAll(resp.Body)
	enc := ""
	if resp.Header.Get("Content-Encoding") == "gzip" && len(b) > 0 {
		if g, e := gzip.NewReader(bytes.NewReader(b)); e == nil {
			p, e := io.ReadAll(g)
			p = []byte(norm(string(p), port))
			enc = fmt.Sprintf(" plain[%d %x %v]", len(p), sha256.Sum256(p), e)
		} else {
			enc = e.Error()
		}
	}
	flushed := enc != "" && (strings.Contains(raw, " /api/") || strings.Contains(raw, " /dir/")) // the compressed size follows the upstream's writes
	text := norm(string(b), port)
	if len(text) > 3000 || enc != "" || resp.Header.Get("Content-Encoding") != "" {
		text = fmt.Sprintf("[%d %x]", len(text), sha256.Sum256([]byte(text)))
		if flushed {
			text = "[flushed]"
		}
	}
	return reply{inter + resp.Proto + " " + resp.Status, headers(resp, port), fmt.Sprintf("%s%s err=%v", norm(text, port), enc, err)}
}

var (
	errID    = regexp.MustCompile(`\{id=[^}]*\}`)
	nonce    = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}`)
	boundary = regexp.MustCompile(`(boundary=|--)[0-9a-f]{60}`)
	local    = regexp.MustCompile(`[0-9.]+:[0-9]+->[0-9.]+:`)
)

func norm(s string, port int) string {
	s = strings.ReplaceAll(s, fmt.Sprint(port), "PORT")
	s = nonce.ReplaceAllString(boundary.ReplaceAllString(s, "${1}BOUNDARY"), "NONCE")
	return local.ReplaceAllString(errID.ReplaceAllString(s, "ID"), "LOCAL->LOCAL:")
}

func headers(r *http.Response, port int) string {
	var out []string
	for k, vs := range r.Header {
		if k == "Date" {
			vs = []string{fmt.Sprint(len(vs))}
		}
		for _, v := range vs {
			out = append(out, k+": "+norm(v, port))
		}
	}
	sort.Strings(out)
	return fmt.Sprintf("%s | cl=%d te=%v close=%v tr=%v", strings.Join(out, " | "), r.ContentLength, r.TransferEncoding, r.Close, r.Trailer)
}

func upstream(port int) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") == "echo" {
			c, rw, _ := w.(http.Hijacker).Hijack()
			io.WriteString(c, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: echo\r\n\r\n")
			b := make([]byte, 5)
			io.ReadFull(rw, b)
			c.Write(b)
			c.Close()
			return
		}
		b, err := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/api/stream":
			for i := range 5 {
				fmt.Fprintf(w, "part %d\n", i)
				w.(http.Flusher).Flush()
				time.Sleep(10 * time.Millisecond)
			}
			return
		case "/api/503":
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(503)
		case "/api/nocontent":
			w.WriteHeader(204)
			return
		case "/api/trailer":
			w.Header().Set("Trailer", "X-Sum")
			io.WriteString(w, "body")
			w.Header().Set("X-Sum", "42")
			return
		case "/api/cookies":
			w.Header().Add("Set-Cookie", "a=1")
			w.Header().Add("Set-Cookie", "b=2; Path=/")
		case "/api/big":
			w.Header().Set("Content-Type", "text/plain")
			w.Write(bytes.Repeat([]byte("0123456789abcde\n"), 200000))
			return
		}
		var hs []string
		for k, v := range r.Header {
			hs = append(hs, k+"="+strings.Join(v, ","))
		}
		sort.Strings(hs)
		fmt.Fprintf(w, "%s %s host=%s cl=%d te=%v n=%d sum=%x err=%v tr=%v\n%s\n", r.Method, r.URL, r.Host, r.ContentLength, r.TransferEncoding, len(b), sha256.Sum256(b), err != nil, r.Trailer, strings.Join(hs, "\n"))
	})
	panic(http.ListenAndServe(fmt.Sprintf("localhost:%d", port), nil))
}

type server struct {
	name string
	p1   int
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
}

func start(name string, p1, up int, dir string, args ...string) *server {
	f := filepath.Join(dir, name+".json")
	os.WriteFile(f, fmt.Appendf(nil, cfg, p1, p1+1, up, filepath.Join(dir, "site"), deadPort), 0o644)
	s := &server{name: name, p1: p1, cmd: exec.Command(args[0], append(args[1:], f)...)}
	s.cmd.Env = append(os.Environ(), "XDG_DATA_HOME="+filepath.Join(dir, "store-"+name), "XDG_CONFIG_HOME="+filepath.Join(dir, "store-"+name))
	s.in, _ = s.cmd.StdinPipe()
	o, _ := s.cmd.StdoutPipe()
	s.out = bufio.NewReader(o)
	e, _ := os.Create(filepath.Join(dir, name+".err"))
	s.cmd.Stderr = e
	t := time.Now()
	if err := s.cmd.Start(); err != nil {
		panic(err)
	}
	line, err := s.out.ReadString('\n')
	fmt.Println(name, strings.TrimSpace(line), err, time.Since(t).Round(100*time.Millisecond))
	if strings.TrimSpace(line) != "READY" {
		os.Exit(9)
	}
	return s
}

func main() {
	dir := os.Args[1]
	site := filepath.Join(dir, "site")
	os.MkdirAll(filepath.Join(site, "dir", "deep"), 0o755)
	os.MkdirAll(filepath.Join(site, "idx"), 0o755)
	mt := time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)
	big := make([]byte, 6<<20)
	x := uint32(1)
	for i := range big {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		big[i] = byte(x)
	}
	for n, c := range map[string]string{"a.txt": "hello file\n", "long.txt": strings.Repeat("the quick brown fox jumps over the lazy dog\n", 500), "page.html": "<html><title>t</title>" + strings.Repeat("<p>x</p>", 100), "data.json": `{"a":[1,2,3]}`, "big.bin": string(big), "hidden.txt": "no", "noext": "plain <b>", "dir/one.css": "a{}", "dir/ü name&<x>.txt": "u", "dir/deep/z.js": "1", "idx/index.html": "<h1>idx</h1>", "empty.txt": ""} {
		p := filepath.Join(site, n)
		os.WriteFile(p, []byte(c), 0o644)
		os.Chtimes(p, mt, mt)
	}
	for _, d := range []string{"dir/deep", "dir", "idx", ""} {
		os.Chtimes(filepath.Join(site, d), mt, mt)
	}
	go upstream(18099)
	var ss []*server
	if len(os.Args) > 3 {
		ss = append(ss, start("go", 18010, 18099, dir, os.Args[2]), start("cs", 18020, 18099, dir, "dotnet", os.Args[3]))
	} else {
		ss = append(ss, start("go", 18010, 18099, dir, os.Args[2]), start("cs", 18020, 18099, dir, os.Args[2]))
	}
	fill := strings.Repeat("payload.", 20000)
	et := fmt.Sprintf(`"%s"`, "")
	if m := regexp.MustCompile(`Etag: (\S+)`).FindStringSubmatch(get(ss[0].p1, rq("GET", "/a.txt")).head); m != nil {
		et = m[1]
	}
	reqs := []struct {
		srv int
		raw string
	}{}
	add := func(srv int, raw string) {
		reqs = append(reqs, struct {
			srv int
			raw string
		}{srv, raw})
	}
	for _, p := range []string{"/a.txt", "/long.txt", "/page.html", "/data.json", "/noext", "/empty.txt", "/hidden.txt", "/nope", "/", "/dir", "/dir/", "/dir/?sort=size&order=desc", "/dir/?limit=1&offset=1", "/idx/", "/idx", "/idx/index.html", "/dir/%C3%BC%20name&%3Cx%3E.txt", "/a.txt/", "/dir/../a.txt", "//a.txt", "/%2e%2e/a.txt", "/big.bin", "/old/x?y=1&z", "/rw/a.txt", "/rw/dir/", "/sub/one.css", "/boom", "/cel/1", "/id/42/bob", "/id/x/bob", "/x?k=1", "/x?k=3", "/a.txt?k=1", "/a.txt?q=v%20w%22", "/dead/x", "/api/echo?a=b;c", "/api/stream", "/api/503", "/api/nocontent", "/api/trailer", "/api/cookies", "/api/big", "/api/a%2Fb"} {
		add(0, rq("GET", p))
	}
	for _, e := range []string{"gzip", "zstd", "gzip, zstd", "br", "gzip;q=0.5, zstd;q=0.1", "*", "identity"} {
		add(0, rq("GET", "/long.txt", "Accept-Encoding: "+e))
		add(0, rq("GET", "/a.txt", "Accept-Encoding: "+e))
	}
	add(0, rq("GET", "/dir/", "Accept: application/json"))
	add(0, rq("GET", "/dir/", "Accept: text/plain"))
	add(0, rq("GET", "/api/big", "Accept-Encoding: gzip"))
	add(0, rq("HEAD", "/long.txt", "Accept-Encoding: gzip"))
	for _, p := range []string{"/a.txt", "/nope", "/dir/", "/big.bin", "/api/echo"} {
		add(0, rq("HEAD", p))
	}
	for _, r := range []string{"0-4", "5-", "-3", "0-0,4-6", "100-200", "abc", "2-1"} {
		add(0, rq("GET", "/a.txt", "Range: bytes="+r))
	}
	add(0, rq("GET", "/big.bin", "Range: bytes=1000000-3000000"))
	add(0, rq("GET", "/a.txt", "Range: bytes=0-1", "If-Range: "+et))
	add(0, rq("GET", "/a.txt", "Range: bytes=0-1", `If-Range: "zz"`))
	add(0, rq("GET", "/a.txt", "If-None-Match: "+et))
	add(0, rq("GET", "/a.txt", `If-None-Match: "zz", W/`+et))
	add(0, rq("GET", "/long.txt", "If-None-Match: *", "Accept-Encoding: gzip"))
	add(0, rq("GET", "/a.txt", `If-Match: "zz"`))
	add(0, rq("GET", "/a.txt", "If-Modified-Since: Mon, 04 Mar 2024 05:06:07 GMT"))
	add(0, rq("GET", "/a.txt", "If-Modified-Since: Sun, 03 Mar 2024 05:06:07 GMT"))
	add(0, rq("GET", "/a.txt", "If-Unmodified-Since: Sun, 03 Mar 2024 05:06:07 GMT"))
	add(0, rq("POST", "/a.txt", "Content-Length: 0"))
	add(0, rq("OPTIONS", "/a.txt"))
	add(0, rq("DELETE", "/m/7"))
	add(0, rq("PATCH", "/m/8", "Content-Length: 0"))
	add(0, rq("GET", "/z", "X-Kind: abc"))
	add(0, rq("GET", "/z", "X-Kind: b"))
	add(0, rq("GET", "/z", "X-Kind: c"))
	add(0, rq("POST", "/api/up", fmt.Sprintf("Content-Length: %d", len(fill)), "Content-Type: text/x")+fill)
	add(0, rq("POST", "/api/up", "Transfer-Encoding: chunked", "Trailer: X-T")+"5\r\nhello\r\n"+fmt.Sprintf("%x\r\n%s\r\n", len(fill), fill)+"0\r\nX-T: end\r\n\r\n")
	add(0, rq("PUT", "/api/up", "Content-Length: 3", "Expect: 100-continue")+"abc")
	add(0, rq("GET", "/api/fwd", "X-Forwarded-For: unknown", "Te: trailers", "Keep-Alive: 3", "Accept-Encoding: gzip"))
	add(0, "GET /api/ws HTTP/1.1\r\nHost: h.test\r\nConnection: Upgrade\r\nUpgrade: echo\r\n\r\n")
	add(0, "GET /a.txt HTTP/1.0\r\n\r\n")
	add(0, "GET /a.txt HTTP/1.1\r\n\r\n")
	add(0, "BAD\r\n\r\n")
	add(0, "GET /a.txt HTTP/1.1\r\nHost: h\r\nBad Header: x\r\n\r\n")
	add(1, strings.Replace(rq("GET", "/"), "h.test", "a.test", 1))
	add(1, strings.Replace(rq("GET", "/"), "h.test", "A.TEST:99", 1))
	add(1, strings.Replace(rq("GET", "/"), "h.test", "sub.b.test", 1))
	add(1, rq("POST", "/lim", "Content-Length: 900")+fill[:900])
	add(1, rq("POST", "/lim", "Content-Length: 5000")+fill[:5000])
	bad := 0
	count := map[string]int{}
	compare := func(i int) {
		r := reqs[i]
		a, b := get(ss[0].p1+r.srv, r.raw), get(ss[1].p1+r.srv, r.raw)
		count[a.status]++
		if a != b {
			bad++
			fmt.Printf("DIFF %d %s\n", i, strings.ReplaceAll(cut(r.raw, 160), "\r\n", " / "))
			if a.status != b.status {
				fmt.Println("  status\n   go", a.status, "\n   cs", b.status)
			}
			if a.head != b.head {
				fmt.Println("  head\n   go", a.head, "\n   cs", b.head)
			}
			if a.body != b.body {
				fmt.Println("  body\n   go", cut(a.body, 700), "\n   cs", cut(b.body, 700))
			}
		}
	}
	for i := range reqs {
		compare(i)
	}
	fmt.Println("one by one:", len(reqs), "requests,", bad, "differ", count)
	for _, s := range ss {
		var wg sync.WaitGroup
		var mu sync.Mutex
		seen := map[string]int{}
		t := time.Now()
		for i := range 400 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := []string{"/big.bin", "/long.txt", "/api/echo", "/dir/", "/api/stream"}[i%5]
				r := get(s.p1, rq("GET", p, "Accept-Encoding: gzip"))
				mu.Lock()
				seen[fmt.Sprintf("%s %s %x", p, r.status, sha256.Sum256([]byte(r.head+r.body)))[:60]]++
				mu.Unlock()
			}()
			if i%50 == 49 {
				wg.Wait()
			}
		}
		wg.Wait()
		fmt.Println(s.name, "50 at once, 400 in all:", seen, time.Since(t).Round(10*time.Millisecond))
	}
	bad = 0
	for i := range reqs {
		compare(i)
	}
	fmt.Println("once more after the load:", bad, "differ")
	for _, s := range ss {
		s.in.Close()
		t := time.Now()
		line, _ := io.ReadAll(s.out)
		fmt.Println(s.name, strings.TrimSpace(string(line)), s.cmd.Wait(), time.Since(t).Round(time.Second))
		b, _ := os.ReadFile(filepath.Join(dir, s.name+".err"))
		fmt.Println(s.name, "stderr lines", bytes.Count(b, []byte("\n")))
	}
}

func cut(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func rq(method, path string, hs ...string) string {
	return method + " " + path + " HTTP/1.1\r\nHost: h.test\r\nConnection: close\r\n" + strings.Join(append(hs, ""), "\r\n") + "\r\n"
}
