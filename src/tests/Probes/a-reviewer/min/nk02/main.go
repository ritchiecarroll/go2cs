// Fields and methods named like C# keywords and like members every .NET object has.
package main

import "fmt"

type T struct {
	class, object, this, base, event, params, ref, out, in, is, as, lock, value, null, void int
	Equals, GetHashCode, ToString, GetType, Finalize, MemberwiseClone, Length, Count, Item  int
}

func (t T) sum() int {
	return t.class + t.object + t.this + t.base + t.event + t.params + t.ref + t.out + t.in + t.is + t.as + t.lock + t.value + t.null + t.void + t.Equals + t.GetHashCode + t.ToString + t.GetType + t.Finalize + t.MemberwiseClone + t.Length + t.Count + t.Item
}

type M struct{ v int }

func (m M) class() int        { return m.v + 1 }
func (m M) this() M           { return m }
func (m M) base() string      { return "base" }
func (m M) operator() string  { return "operator" }
func (m M) ToString() string  { return "go ToString" }
func (m M) Equals(o M) bool   { return m.v != o.v }
func (m M) GetHashCode() int  { return -1 }
func (m M) GetType() string   { return "go GetType" }
func (m M) Dispose() string   { return "disposed" }
func (m M) Clone() M          { return M{m.v * 2} }
func (m M) CompareTo(o M) int { return 7 }
func (m M) String() string    { return fmt.Sprint("M", m.v) }
func (m *M) Finalize()        { m.v = -9 }

func main() {
	t := T{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24}
	u := t
	u.Equals++
	m := M{2}
	r := fmt.Sprint(t.sum(), t == u, t.Equals, u.Equals, t.Length, m.class(), m.this().v, m.base(), m.operator(), m.ToString(), m.Equals(m), m.Equals(M{3}), m == M{2}, m.GetHashCode(), m.GetType(), m.Dispose(), m.Clone(), m.CompareTo(m), m)
	m.Finalize()
	mm := map[M]int{{1}: 1, {2}: 2}
	fmt.Println(r, m.v, mm[M{2}], len(mm), fmt.Sprintf("%v %+v %T", m, t.class, m))
}
