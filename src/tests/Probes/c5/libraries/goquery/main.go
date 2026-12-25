package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const page = `<!DOCTYPE html><html><head><title>Metal</title><meta charset=utf-8></head><body><div class="main"><div class="sidebar-reviews">
<article><div class="content-block"><a href="/r/1">Band &amp; Co</a><i>First Album</i><p>5 stars</p></div></article>
<article data-n=2><div class="content-block"><a href="/r/2" class="hot x">Zwei</a><i>Zweites</i></div></article>
</div><ul id=l><li>1<li>2<li class=c>3<li>4</ul><p>unclosed <b>bold<p>next</div></body></html>`

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, page) }))
	defer server.Close()
	res, err := http.Get(server.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	doc.Find(".sidebar-reviews article .content-block").Each(func(i int, s *goquery.Selection) {
		band := s.Find("a").Text()
		title := s.Find("i").Text()
		href, ok := s.Find("a").Attr("href")
		fmt.Printf("Review %d: %s - %s %s %v\n", i, band, title, href, ok)
	})
	fmt.Println(doc.Find("title").Text(), doc.Find("li").Length(), doc.Find("li:nth-child(2n)").Text(), doc.Find("li.c").Next().Text(), doc.Find("#l").Children().Not(".c").Length())
	fmt.Println(doc.Find("a[href$='2']").HasClass("hot"), doc.Find("article:has(p) a").Text(), doc.Find("li:contains('4')").Index())
	doc.Find("a.hot").SetAttr("href", "/new?a=1&b=2").AddClass("y").RemoveClass("x").SetText("<Zwei>")
	doc.Find("ul").AppendHtml("<li>five</li>").PrependHtml("<li>zero</li>")
	doc.Find("article").First().Remove()
	html, err := doc.Html()
	fmt.Println(html, err)
	texts := doc.Find("li").Map(func(i int, s *goquery.Selection) string { return strings.ToUpper(s.Text()) })
	fmt.Println(texts, goquery.Map(doc.Find("li"), func(i int, s *goquery.Selection) int { return len(s.Text()) }))
	for i, s := range doc.Find("p").EachIter() {
		h, _ := goquery.OuterHtml(s)
		fmt.Println(i, h)
	}
}
