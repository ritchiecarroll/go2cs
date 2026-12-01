// CSV to XML converter, the way a newcomer would write it.
package main

import (
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const data = `name,qty,price,note
apple,3,1.25,"fresh, red"
"banana ""big""",12,0.5,
cherry,x,2,"multi
line"
`

type Item struct {
	XMLName xml.Name `xml:"item"`
	ID      int      `xml:"id,attr"`
	Name    string   `xml:"name"`
	Qty     int      `xml:"qty,omitempty"`
	Price   float64  `xml:"price"`
	Note    string   `xml:",comment"`
	Tags    []string `xml:"tags>tag"`
}

type Inventory struct {
	XMLName xml.Name `xml:"urn:shop inventory"`
	Version string   `xml:"version,attr"`
	Items   []Item   `xml:"item"`
	Total   float64  `xml:"total"`
}

func main() {
	r := csv.NewReader(strings.NewReader(data))
	header, _ := r.Read()
	fmt.Println("header", header, len(header))
	inv := Inventory{Version: "1.0"}
	id := 0
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("csv error:", err)
			continue
		}
		id++
		qty, err := strconv.Atoi(rec[1])
		if err != nil {
			fmt.Printf("row %d: bad qty %q: %v\n", id, rec[1], err)
		}
		price, _ := strconv.ParseFloat(rec[2], 64)
		line, col := r.FieldPos(3)
		fmt.Printf("row %d fields=%q note at %d:%d offset=%d\n", id, rec, line, col, r.InputOffset())
		inv.Items = append(inv.Items, Item{ID: id, Name: rec[0], Qty: qty, Price: price, Note: rec[3], Tags: []string{"t" + strconv.Itoa(id)}})
		inv.Total += float64(qty) * price
	}
	bad := csv.NewReader(strings.NewReader("a,b\nc\n\"unterminated\n"))
	_, err := bad.ReadAll()
	var pe *csv.ParseError
	fmt.Println("readall:", err, errors.As(err, &pe))
	bad2 := csv.NewReader(strings.NewReader("a;b;\"c\"\n# comment\nd;e;f\n"))
	bad2.Comma = ';'
	bad2.Comment = '#'
	all, err := bad2.ReadAll()
	fmt.Println(all, err)
	lazy := csv.NewReader(strings.NewReader("a \"b\",c\n"))
	lazy.LazyQuotes = true
	lazy.TrimLeadingSpace = true
	fmt.Println(lazy.Read())

	w := csv.NewWriter(os.Stdout)
	w.Write([]string{"has,comma", "has \"quote\"", "plain", "", " lead"})
	w.Write([]string{"line\nbreak"})
	w.UseCRLF = false
	w.Flush()
	fmt.Println("csv writer err:", w.Error())

	out, err := xml.MarshalIndent(inv, "", "  ")
	fmt.Println(xml.Header + string(out))
	fmt.Println("marshal err:", err)

	var back Inventory
	err = xml.Unmarshal(out, &back)
	fmt.Println("unmarshal:", err, back.Version, len(back.Items), back.Items[1].Name, back.Items[0].Note, back.Items[2].Tags, back.Total)

	// decoding foreign xml with attrs, chardata, innerxml and any
	type Link struct {
		Href string `xml:"href,attr"`
		Text string `xml:",chardata"`
	}
	type Doc struct {
		Title string   `xml:"head>title"`
		Links []Link   `xml:"body>a"`
		Inner string   `xml:",innerxml"`
		Lang  string   `xml:"lang,attr"`
		Other []string `xml:",any"`
	}
	src := `<html lang="en"><head><title>T &amp; U</title></head><body><a href="/x">X</a><a href="/y"><![CDATA[<Y>]]></a></body><foot>f</foot></html>`
	var d Doc
	err = xml.Unmarshal([]byte(src), &d)
	fmt.Printf("%v %q %q %+v %q %d\n", err, d.Title, d.Lang, d.Links, d.Other, len(d.Inner))
	err = xml.Unmarshal([]byte("<a><b></a>"), &d)
	fmt.Println("bad xml:", err)

	// token stream
	dec := xml.NewDecoder(strings.NewReader(`<?xml version="1.0"?><r a="1"><!-- c --><x/>text</r>`))
	for {
		t, err := dec.Token()
		if err != nil {
			fmt.Println("tokens end:", err)
			break
		}
		switch v := t.(type) {
		case xml.StartElement:
			fmt.Println("start", v.Name.Local, v.Attr)
		case xml.EndElement:
			fmt.Println("end", v.Name.Local)
		case xml.CharData:
			fmt.Printf("chardata %q\n", string(v))
		case xml.Comment:
			fmt.Printf("comment %q\n", string(v))
		case xml.ProcInst:
			fmt.Printf("procinst %s %q\n", v.Target, string(v.Inst))
		}
	}
	var sb strings.Builder
	xml.EscapeText(&sb, []byte(`a<b>&"c"'`))
	fmt.Println(sb.String())
}
