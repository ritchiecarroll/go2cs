package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"golang.org/x/net/context/ctxhttp"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/net/html/charset"
	"golang.org/x/net/http/httpguts"
	"golang.org/x/net/http/httpproxy"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
	"golang.org/x/net/websocket"
)

func links(n *html.Node, found *[]string) {
	if n.DataAtom == atom.A {
		for _, a := range n.Attr {
			if a.Key == "href" {
				*found = append(*found, a.Val)
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		links(c, found)
	}
}

func main() {
	doc, err := html.Parse(strings.NewReader(`<p>One<a href="/a?x=1&amp;y=2">two</a><br><a href=b>three</b></p>`))
	var found []string
	links(doc, &found)
	var b strings.Builder
	fmt.Println(err, found, html.Render(&b, doc))
	fmt.Println(b.String(), html.EscapeString("<&>"))

	name, err := idna.Lookup.ToASCII("bücher.example")
	back, _ := idna.ToUnicode(name)
	fmt.Println(name, back, err)
	site, err := publicsuffix.EffectiveTLDPlusOne("a.b.example.co.uk")
	fmt.Println(site, err)
	r, err := charset.NewReader(strings.NewReader("caf\xe9"), "text/plain; charset=latin1")
	text, _ := io.ReadAll(r)
	fmt.Println(string(text), err, httpguts.ValidHeaderFieldName("X y"))

	m := dnsmessage.Message{Header: dnsmessage.Header{ID: 7, Response: true}, Questions: []dnsmessage.Question{{Name: dnsmessage.MustNewName("go.dev."), Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET}},
		Answers: []dnsmessage.Resource{{Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName("go.dev."), Class: dnsmessage.ClassINET, TTL: 60}, Body: &dnsmessage.AResource{A: [4]byte{127, 0, 0, 1}}}}}
	wire, err := m.Pack()
	var n dnsmessage.Message
	fmt.Println(len(wire), err, n.Unpack(wire), n.Answers[0].Body.(*dnsmessage.AResource).A, n.Questions[0].Name)

	var h strings.Builder
	e := hpack.NewEncoder(&h)
	e.WriteField(hpack.HeaderField{Name: ":method", Value: "GET"})
	e.WriteField(hpack.HeaderField{Name: "x-kind", Value: "book"})
	fields, err := hpack.NewDecoder(4096, nil).DecodeFull([]byte(h.String()))
	fmt.Println(fields, err)

	proxy := (&httpproxy.Config{HTTPProxy: "http://proxy.example:80", NoProxy: "go.dev"}).ProxyFunc()
	u, _ := url.Parse("http://x.example/")
	v, _ := url.Parse("http://go.dev/")
	p, _ := proxy(u)
	q, _ := proxy(v)
	fmt.Println(p, q)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, r.Proto, " ", r.URL.Path) })
	s := httptest.NewUnstartedServer(mux)
	fmt.Println(http2.ConfigureServer(s.Config, &http2.Server{MaxConcurrentStreams: 10}))
	s.TLS = s.Config.TLSConfig
	s.EnableHTTP2 = true
	s.StartTLS()
	answer, err := ctxhttp.Get(context.Background(), s.Client(), s.URL+"/two")
	body, _ := io.ReadAll(answer.Body)
	fmt.Println(string(body), err)
	s.Close()

	echo := httptest.NewServer(websocket.Handler(func(c *websocket.Conn) { io.Copy(c, c) }))
	c, err := websocket.Dial(strings.Replace(echo.URL, "http", "ws", 1), "", "http://localhost/")
	fmt.Println(err)
	websocket.JSON.Send(c, map[string]int{"a": 1})
	var got map[string]int
	fmt.Println(websocket.JSON.Receive(c, &got), got)
	c.Close()
	echo.Close()
}
