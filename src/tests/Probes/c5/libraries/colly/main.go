package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/antchfx/htmlquery"
	"github.com/antchfx/jsonquery"
	"github.com/antchfx/xmlquery"
	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/extensions"
	"github.com/gocolly/colly/v2/queue"
	"github.com/microcosm-cc/bluemonday"
)

func main() {
	mux := http.NewServeMux()
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<html><head><title>T "+r.URL.Path+"</title></head><body>"+body+"</body></html>")
		}
	}
	mux.HandleFunc("/", page(`<a href="/a">A</a><a href="b?x=1#f">B</a><a href="http://other.invalid/">O</a><ul><li class=i data-k=1>one</li><li class=i>two</li></ul>`))
	mux.HandleFunc("/a", page(`<a href="/">home</a><a href="/c">C</a><p id=p>para <b>bold</b></p>`))
	mux.HandleFunc("/b", page(`<table><tr><td>1</td><td>2</td></tr></table>`))
	mux.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "gone", 410) })
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "User-agent: *\nDisallow: /private") })
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		http.SetCookie(w, &http.Cookie{Name: "s", Value: r.Form.Get("u")})
		fmt.Fprint(w, "in ", r.Form.Encode(), r.Header.Get("X-T"))
	})
	mux.HandleFunc("/xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprint(w, `<?xml version="1.0"?><r><i n="1">a</i><i n="2">b</i></r>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	rel := func(s string) string { return strings.ReplaceAll(s, srv.URL, "S") }
	c := colly.NewCollector(colly.AllowedDomains("127.0.0.1"), colly.MaxDepth(3), colly.UserAgent("ua"))
	c.IgnoreRobotsTxt = false
	c.OnRequest(func(r *colly.Request) { r.Headers.Set("X-T", "t"); r.Ctx.Put("u", rel(r.URL.String())) })
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		err := e.Request.Visit(e.Attr("href"))
		fmt.Println("link", e.Text, rel(e.Request.AbsoluteURL(e.Attr("href"))), e.Index, rel(fmt.Sprint(err)))
	})
	type li struct {
		Items []string `selector:"li.i"`
		K     string   `selector:"li.i" attr:"data-k"`
	}
	c.OnHTML("ul", func(e *colly.HTMLElement) {
		var l li
		fmt.Println(e.Unmarshal(&l), l, e.ChildTexts("li"), e.ChildAttr("li", "data-k"))
	})
	c.OnXML("//td[2]", func(e *colly.XMLElement) { fmt.Println("xpath", e.Text, e.Name) })
	c.OnResponse(func(r *colly.Response) {
		fmt.Println("resp", r.Ctx.Get("u"), r.StatusCode, len(r.Body), r.Headers.Get("Content-Type"))
	})
	c.OnError(func(r *colly.Response, err error) { fmt.Println("error", r.StatusCode, err) })
	c.OnScraped(func(r *colly.Response) { fmt.Println("done", rel(r.Request.URL.String()), r.Request.Depth) })
	fmt.Println(c.Visit(srv.URL+"/"), rel(fmt.Sprint(c.Visit(srv.URL+"/"))), c.Visit(srv.URL+"/private"), c.Post(srv.URL+"/login", map[string]string{"u": "me", "p": "é"}))
	fmt.Println(c.Cookies(srv.URL + "/"))
	fmt.Println(c.Visit(srv.URL + "/xml"))
	a := colly.NewCollector(colly.Async(true))
	extensions.Referer(a)
	a.Limit(&colly.LimitRule{DomainGlob: "*", Parallelism: 2, RandomDelay: time.Millisecond})
	var mu sync.Mutex
	var got []string
	a.OnResponse(func(r *colly.Response) { mu.Lock(); got = append(got, r.Request.URL.RequestURI()); mu.Unlock() })
	for i := range 10 {
		a.Visit(fmt.Sprint(srv.URL, "/a?", i))
	}
	a.Wait()
	sort.Strings(got)
	fmt.Println(got)
	q, _ := queue.New(2, &queue.InMemoryQueueStorage{MaxSize: 100})
	b := colly.NewCollector()
	n := 0
	b.OnResponse(func(*colly.Response) { mu.Lock(); n++; mu.Unlock() })
	for i := range 5 {
		q.AddURL(fmt.Sprint(srv.URL, "/b?", i))
	}
	fmt.Println(q.Run(b), n)
	h, _ := htmlquery.Parse(strings.NewReader(`<div><a href=1>x</a><a href=2 class=c>y</a><p>z</p></div>`))
	fmt.Println(len(htmlquery.Find(h, "//a[@href>1]")), htmlquery.InnerText(htmlquery.FindOne(h, "//a[last()]")), htmlquery.SelectAttr(htmlquery.FindOne(h, "//a[contains(@class,'c')]"), "href"), htmlquery.OutputHTML(htmlquery.FindOne(h, "//p/.."), true))
	_, err := htmlquery.Query(h, "//a[")
	fmt.Println(err)
	x, _ := xmlquery.Parse(strings.NewReader(`<?xml version="1.0"?><s:b xmlns:s="u"><s:k id="1"><t>A &amp; B</t><p>1.5</p></s:k><s:k id="2"><t><![CDATA[<c>]]></t><p>2</p></s:k></s:b>`))
	for _, k := range xmlquery.Find(x, "//s:k[p>1]") {
		fmt.Println(k.SelectAttr("id"), k.SelectElement("t").InnerText(), k.OutputXML(true))
	}
	j, _ := jsonquery.Parse(strings.NewReader(`{"p":[{"n":"a","v":1},{"n":"b","v":2.5}],"q":null}`))
	fmt.Println(jsonquery.FindOne(j, "//p/*[n='b']/v").Value(), len(jsonquery.Find(j, "//n")))
	pol := bluemonday.UGCPolicy()
	pol.AllowAttrs("class").Matching(bluemonday.SpaceSeparatedTokens).OnElements("p")
	fmt.Println(pol.Sanitize(`<a onblur="alert(1)" href="http://www.x.y">G</a><script>x</script><p class="a b" style="color:red">t<img src="javascript:1" alt=q></p><b>é &lt;`), bluemonday.StrictPolicy().Sanitize("<b>x</b> & y"))
}
