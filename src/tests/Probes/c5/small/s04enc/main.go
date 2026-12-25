package main

import (
	"bytes"
	"compress/gzip"
	"container/heap"
	"container/list"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"hash/crc32"
	"hash/fnv"
	"html"
	"io"
	"math/big"
	"math/bits"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

type Header struct {
	Magic   [4]byte
	Version uint16
	Flags   uint8
	_       uint8
	Size    uint32
	Offs    [2]int64
}
type Employee struct {
	XMLName xml.Name  `xml:"employee" json:"-"`
	ID      int       `xml:"id,attr" json:"id" db:"emp_id,pk"`
	Name    string    `xml:"name" json:"name" db:"name"`
	Salary  float64   `xml:"pay>salary" json:"salary,string" db:"-"`
	Hired   time.Time `xml:"hired" json:"hired"`
	Skills  []string  `xml:"skill" json:"skills"`
	Boss    *Boss     `xml:"manager" json:"boss,omitempty"`
}
type Item struct {
	pri  int
	name string
	idx  int
}
type PQ []*Item

func (q PQ) Len() int           { return len(q) }
func (q PQ) Less(i, j int) bool { return q[i].pri > q[j].pri }
func (q PQ) Swap(i, j int)      { q[i], q[j] = q[j], q[i]; q[i].idx, q[j].idx = i, j }
func (q *PQ) Push(x any)        { it := x.(*Item); it.idx = len(*q); *q = append(*q, it) }
func (q *PQ) Pop() any          { o := *q; it := o[len(o)-1]; *q = o[:len(o)-1]; return it }

type LRU struct {
	cap int
	l   *list.List
	m   map[string]*list.Element
}

func (c *LRU) Get(k string) (v int, ok bool) {
	e, ok := c.m[k]
	if ok {
		c.l.MoveToFront(e)
		v = e.Value.(*Item).pri
	}
	return
}
func (c *LRU) Put(k string, v int) {
	if e, ok := c.m[k]; ok {
		e.Value.(*Item).pri = v
		c.l.MoveToFront(e)
		return
	}
	c.m[k] = c.l.PushFront(&Item{pri: v, name: k})
	if c.l.Len() > c.cap {
		last := c.l.Back()
		delete(c.m, c.l.Remove(last).(*Item).name)
	}
}

type BitSet []uint64

func (b *BitSet) Set(i uint) {
	for uint(len(*b)) <= i/64 {
		*b = append(*b, 0)
	}
	(*b)[i/64] |= 1 << (i % 64)
}
func (b BitSet) Has(i uint) bool { return i/64 < uint(len(b)) && b[i/64]&(1<<(i%64)) != 0 }
func (b BitSet) Count() (n int) {
	for _, w := range b {
		n += bits.OnesCount64(w)
	}
	return
}
func columns(v any) (out []string) {
	t := reflect.TypeOf(v)
	for i := 0; i < t.NumField(); i++ {
		tag, ok := t.Field(i).Tag.Lookup("db")
		if !ok || tag == "-" {
			continue
		}
		name, opt, _ := strings.Cut(tag, ",")
		out = append(out, fmt.Sprintf("%s %s %q", name, t.Field(i).Type, opt))
	}
	return
}

func main() {
	h := Header{Magic: [4]byte{'G', 'O', '2', 'C'}, Version: 0x0102, Flags: 7, Size: 1 << 20, Offs: [2]int64{-1, 5}}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, h)
	raw := bytes.Clone(buf.Bytes())
	var back Header
	err := binary.Read(&buf, binary.LittleEndian, &back)
	fmt.Println(hex.EncodeToString(raw), len(raw), back == h, err, binary.BigEndian.Uint16(raw[4:]), buf.Len())
	fmt.Printf("%x\n%x\n%08x %d\n", sha256.Sum256(raw), md5.Sum([]byte("hi")), crc32.ChecksumIEEE(raw), func() uint32 { f := fnv.New32a(); io.WriteString(f, "go"); return f.Sum32() }())
	mac := hmac.New(sha256.New, []byte("key"))
	mac.Write(raw)
	sig := mac.Sum(nil)
	fmt.Println(base64.URLEncoding.EncodeToString(sig)[:12], hmac.Equal(sig, sig[:31]))
	var z bytes.Buffer
	zw := gzip.NewWriter(&z)
	zw.Write(bytes.Repeat([]byte("abc"), 1000))
	zw.Close()
	zr, err := gzip.NewReader(&z)
	un, _ := io.ReadAll(zr)
	fmt.Println(len(un), string(un[:4]), err)
	e := Employee{ID: 7, Name: "Ann & <Bo>", Salary: 1234.5, Hired: time.Date(2020, time.February, 29, 0, 0, 0, 0, time.UTC), Skills: []string{"go", "c#"}, Boss: &Boss{ID: 1}}
	js, _ := json.MarshalIndent(e, "", " ")
	fmt.Println(string(js))
	xs, err := xml.Marshal(e)
	fmt.Println(string(xs), err)
	var e2, e3 Employee
	fmt.Println(json.Unmarshal(js, &e2), xml.Unmarshal(xs, &e3), e2.Hired.Equal(e.Hired), e3.Salary, e3.Boss.ID, e3.Skills, reflect.DeepEqual(e2.Skills, e3.Skills))
	fmt.Println(columns(e))
	var generic map[string]any
	json.Unmarshal([]byte(`{"a":[1,2.5,"x",null,true],"b":{"c":1e3}}`), &generic)
	fmt.Println(generic, generic["a"].([]any)[1].(float64)+1, generic["b"].(map[string]any)["c"])
	err = json.Unmarshal([]byte(`{"id":"x"}`), &e2)
	fmt.Println(err)
	rd := csv.NewReader(strings.NewReader("name,qty,price\n\"Pen, blue\",3,1.25\npad,x,2\nink,2\n"))
	rd.FieldsPerRecord = -1
	rows, err := rd.ReadAll()
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	sum := 0.
	for i, r := range rows {
		if i > 0 {
			q, err := strconv.Atoi(r[1])
			if err != nil {
				fmt.Fprintf(tw, "%s\t%v\t\n", r[0], err)
				continue
			}
			p := 0.
			if len(r) > 2 {
				p, _ = strconv.ParseFloat(r[2], 64)
			}
			sum += float64(q) * p
			r = append(r, strconv.FormatFloat(float64(q)*p, 'f', 2, 64))
		}
		fmt.Fprintln(tw, strings.Join(r, "\t")+"\t")
	}
	tw.Flush()
	fmt.Println(sum, err, len(rows))
	pq := PQ{}
	for i, w := range []string{"low", "high", "mid"} {
		heap.Push(&pq, &Item{pri: []int{1, 9, 5}[i], name: w})
	}
	pq[pq.Len()-1].pri = 20
	heap.Fix(&pq, pq.Len()-1)
	for pq.Len() > 0 {
		it := heap.Pop(&pq).(*Item)
		fmt.Print(it.name, it.pri, " ")
	}
	c := LRU{2, list.New(), map[string]*list.Element{}}
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Put("c", 3)
	_, okb := c.Get("b")
	va, oka := c.Get("a")
	fmt.Println(okb, va, oka, len(c.m))
	var bs BitSet
	for _, i := range []uint{1, 63, 64, 200, 1} {
		bs.Set(i)
	}
	fmt.Println(bs.Count(), bs.Has(64), bs.Has(65), bs.Has(9999), len(bs), bits.Len(255), bits.Reverse8(1), bits.TrailingZeros32(8), bits.RotateLeft32(1, 31))
	f := big.NewInt(1)
	for i := int64(2); i <= 30; i++ {
		f.Mul(f, big.NewInt(i))
	}
	q, m := new(big.Int).DivMod(f, big.NewInt(1_000_007), new(big.Int))
	fmt.Println(f, q, m, f.BitLen(), new(big.Int).Exp(big.NewInt(2), big.NewInt(100), nil), big.NewRat(3, 6))
	d := 90*time.Minute + 30*time.Second
	t0 := e.Hired.AddDate(1, 0, 0)
	fmt.Println(d, d.Hours(), t0.Format("Mon Jan 2 2006"), t0.Weekday(), t0.YearDay(), t0.Sub(e.Hired), e.Hired.Format(time.RFC1123), t0.Truncate(24*time.Hour).Unix())
	pt, err := time.Parse("2006-01-02 15:04", "2024-13-01 10:00")
	fmt.Println(pt.IsZero(), err)
	pd, err := time.ParseDuration("1h15m30.5s")
	fmt.Println(pd, pd.Round(time.Minute), err)
	fmt.Println(filepath.Join("a", "../b", "c.txt"), filepath.Ext("x.tar.gz"), filepath.Base("/a/b/"), html.EscapeString("<a & 'b'>"), strconv.Quote("tab\t\"é\x00"))
	v := reflect.ValueOf(&e).Elem()
	v.FieldByName("Name").SetString("Zoe")
	v.Field(1).SetInt(v.Field(1).Int() * 2)
	fmt.Println(e.Name, e.ID, v.Kind(), v.NumField(), reflect.TypeOf(pq), reflect.TypeOf(columns), v.FieldByName("Skills").Len())
	fmt.Fprintf(os.Stdout, "%v %+v\n", h, *pqItem())
}
func pqItem() *Item { return &Item{name: "n"} }

type Boss struct {
	ID   int   `xml:"id,attr" json:"id"`
	Next *Boss `xml:"next" json:"next,omitempty"`
}
