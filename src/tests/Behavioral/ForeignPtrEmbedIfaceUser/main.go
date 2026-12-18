// ForeignPtrEmbedIfaceUser is the consumer half of the foreign-pointer-embed interface-adapter
// guard. It adapts (1) a LOCAL struct embedding a FOREIGN pointer to an interface by VALUE and by
// POINTER (the net/http http2timeTimer and FlushAfterChunkWriter shapes), and (2) a FOREIGN struct
// with TWO pointer embeds by pointer (the bufio.ReadWriter shape) — all promoted methods live on
// the embeds' ж-extensions, visible here only through metadata. (3) a LOCAL struct NAMED LIKE the
// foreign type it embeds by pointer (sqlx's Conn embedding *sql.Conn, msgp's Reader embedding
// *fwd.Reader): C# cannot give the member its type's name, so it is emitted as ΔList/ΔWriter, and
// the embed's package class lives in a namespace extension lookup reaches only by a using
// (container/list in go.container, text/tabwriter in go.text). A local type declares methods of the
// same names, so a forwarder that loses the hop binds those instead (CS1929). (4) the FOREIGN
// pointer itself cast where a LOCAL type of the same simple name DECLARES the interface method
// (msgp's Reader.Read beside *fwd.Reader, gorm's DB.Exec beside *sql.DB, go-mssqldb's Conn.Close
// beside *tls.Conn): the friend-bridge receiver scan matched by simple name, took the local Ring's
// Len for container/ring's, and forwarded a bare m_box.Len() that binds only the local (CS1929).
// (5) a LOCAL struct embedding a FOREIGN GENERIC pointer (*atomic.Pointer[int]) beside a value embed:
// the generic's methods are extensions over the OPEN type (Load<T>(this ж<Pointer<T>>)), which the
// hop's box-method scan compared with Pointer<nint> by exact type. The hop then provided no member,
// and with a value embed beside it Load and Store left the hop and bound nothing (CS7036). (6) the
// same foreign generic pointer at depth one beside a DEPTH-TWO local provider of Load and Store: Go
// promotes the shallower atomic methods, and the generator that missed them forwarded to the deeper
// local ones instead, which compiled and printed the wrong value.
package main

import (
	"container/list"
	"container/ring"
	"fmt"
	"os"
	"sync/atomic"
	"text/tabwriter"

	"ForeignPtrEmbedIfaceLib"
)

// accumulator is satisfied by meterBox purely through the promoted *Meter methods.
type accumulator interface {
	Add(delta int) int
	Total() int
}

// combo needs members from BOTH of Pair's pointer embeds — each must route to the unique embed
// declaring it.
type combo interface {
	Add(delta int) int
	Set(v int)
	Get() int
}

// meterBox embeds a FOREIGN pointer — the local-struct half of the guard.
type meterBox struct {
	*ForeignPtrEmbedIfaceLib.Meter
}

// lener is satisfied by List through the promoted *list.List Len, a ref extension in go.container.
type lener interface {
	Len() int
}

// List embeds the foreign pointer type it is named like.
type List struct {
	*list.List
}

// flushWriter is satisfied by Writer through the promoted *tabwriter.Writer Write and Flush,
// ж-extensions in go.text.
type flushWriter interface {
	Write(buf []byte) (int, error)
	Flush() error
}

// Writer embeds the foreign pointer type it is named like.
type Writer struct {
	*tabwriter.Writer
}

// sink declares local methods named like the promoted ones, so a mis-bound forwarder finds them.
type sink struct{ n int }

func (s *sink) Len() int                      { return s.n }
func (s *sink) Write(buf []byte) (int, error) { s.n += len(buf); return len(buf), nil }
func (s *sink) Flush() error                  { return nil }

// Ring shares its simple name with container/ring's Ring and declares its own pointer Len.
type Ring struct{ n int }

func (r *Ring) Len() int { return r.n }

// hooks is a value embed beside holder's foreign generic pointer embed.
type hooks struct{ n int }

func (h hooks) Hooks() int { return h.n }

// holder embeds a foreign generic pointer beside a value embed.
type holder struct {
	*atomic.Pointer[int]
	hooks
}

// loadStorer is satisfied by holder through the promoted *atomic.Pointer[int] Load and Store.
type loadStorer interface {
	Load() *int
	Store(*int)
}

// deep provides Load and Store at depth two inside outer.
type deep struct{ v *int }

func (d deep) Load() *int    { return d.v }
func (d *deep) Store(p *int) { d.v = p }

// mid carries deep one level down.
type mid struct{ deep }

// outer embeds a foreign generic pointer at depth one beside mid; Go picks the atomic Load and Store.
type outer struct {
	*atomic.Pointer[int]
	mid
}

func main() {
	// VALUE-form conversion: the generated partial struct forwards Add/Total through the
	// embedded ж<Meter> box; the interface value's copy still aliases the same Meter.
	box := meterBox{Meter: ForeignPtrEmbedIfaceLib.NewMeter()}
	var a accumulator = box
	a.Add(5)
	a.Add(7)
	fmt.Println("value:", a.Total(), box.Total())

	// POINTER-form conversion of the same local struct: the IжAdapter forwards through
	// m_box.Value.Meter.
	var p accumulator = &box
	p.Add(10)
	fmt.Println("pointer:", p.Total(), box.Total())

	// FOREIGN struct with TWO pointer embeds adapted by pointer: Add routes to Meter,
	// Set/Get to Gauge.
	pair := ForeignPtrEmbedIfaceLib.NewPair()
	var c combo = pair
	c.Add(3)
	c.Set(42)
	fmt.Println("pair:", c.Get(), c.Add(1), pair.Total())

	// SAME-NAME pointer embed, adapted by pointer and by value.
	st := List{list.New()}
	st.PushBack(1)
	st.PushBack(2)
	var l lener = &st
	var lv lener = st
	st.PushBack(3)
	fmt.Println("stack:", l.Len(), lv.Len())

	tb := Writer{tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', 0)}
	var w flushWriter = &tb
	w.Write([]byte("col\tval\n"))
	w.Write([]byte("a\t1\n"))
	w.Flush()

	// The FOREIGN *tabwriter.Writer itself, cast where a LOCAL type is also named Writer (gorm casting
	// *sql.DB beside its own DB, go-mssqldb casting *tls.Conn beside its own Conn).
	var fw flushWriter = tabwriter.NewWriter(os.Stdout, 0, 8, 1, ' ', 0)
	fw.Write([]byte("x\ty\n"))
	fw.Flush()
	var fl lener = list.New()
	fmt.Println("foreign list:", fl.Len())
	var fr lener = ring.New(4)
	var lr lener = &Ring{n: 2}
	fmt.Println("foreign ring:", fr.Len(), "local ring:", lr.Len())

	var s lener = &sink{n: 9}
	fmt.Println("sink:", s.Len())

	h := holder{Pointer: new(atomic.Pointer[int]), hooks: hooks{n: 2}}
	x, y := 5, 7
	var hv loadStorer = h
	hv.Store(&x)
	fmt.Println("atomic value:", *hv.Load())
	var hp loadStorer = &h
	hp.Store(&y)
	fmt.Println("atomic pointer:", *hp.Load(), h.Hooks())

	hundred, z, w2 := 100, 11, 13
	o := outer{Pointer: new(atomic.Pointer[int]), mid: mid{deep{v: &hundred}}}
	var ov loadStorer = o
	ov.Store(&z)
	fmt.Println("depth value:", *ov.Load(), *o.mid.deep.v)
	var op loadStorer = &o
	op.Store(&w2)
	fmt.Println("depth pointer:", *op.Load(), *o.mid.deep.v)
}
