// Package sockaddr has the shapes of golang.org/x/sys/unix's and windows' types that are read over raw memory.
package sockaddr

import "unsafe"

// Raw is the first bytes of every address.
type Raw struct {
	Family uint16
	Data   [14]int8
}

// RawAny has room for any address.
type RawAny struct {
	Addr Raw
	Pad  [96]int8
}

type RawInet4 struct {
	Family uint16
	Port   uint16
	Addr   [4]byte
	Zero   [8]uint8
}

type RawUnix struct {
	Family uint16
	Path   [108]int8
}

// Inet4 is the Go form, with the raw one inside.
type Inet4 struct {
	Port int
	Addr [4]byte
	raw  RawInet4
}

type Unix struct {
	Name string
}

type RawService struct {
	Family uint16
	Id     uint16
	Name   [20]uint8
}

// Service is a Go form that holds a string beside the raw one.
type Service struct {
	Id   uint16
	Name string
	raw  RawService
}

// Request is a raw form inside a struct of its own.
type Request struct{ raw RawService }

const (
	FamilyUnix    = 1
	FamilyInet4   = 2
	FamilyService = 3
)

func (sa *Service) Raw() (unsafe.Pointer, uint32) {
	sa.raw.Family = FamilyService
	sa.raw.Id = sa.Id
	copy(sa.raw.Name[:], sa.Name)

	return unsafe.Pointer(&sa.raw), uint32(unsafe.Sizeof(sa.raw))
}

type label string

// Rename writes two names over the raw one, and returns it.
func (sa *Service) Rename(l label) (int, [20]uint8) {
	n := copy(sa.raw.Name[1:4], "abcdef")
	n += copy(sa.raw.Name[4:], l+"-"+label(sa.Name))

	return n, sa.raw.Name
}

func NewRequest(name string) *Request {
	var raw RawService
	copy(raw.Name[:], name)

	return &Request{raw: raw}
}

func (r *Request) Name() []byte { return r.raw.Name[:4] }
func (r *Request) Clear()       { clear(r.raw.Name[:]) }
func (r *Request) Word() uint32 { return *(*uint32)(unsafe.Pointer(&r.raw.Name[:4][0])) }

// Raw fills the raw form and gives its address, as a call that sends does.
func (sa *Inet4) Raw() (unsafe.Pointer, uint32) {
	sa.raw.Family = FamilyInet4
	p := (*[2]byte)(unsafe.Pointer(&sa.raw.Port))
	p[0] = byte(sa.Port >> 8)
	p[1] = byte(sa.Port)
	sa.raw.Addr = sa.Addr

	return unsafe.Pointer(&sa.raw), uint32(unsafe.Sizeof(sa.raw))
}

// Receive copies raw bytes into rsa, as the kernel does.
func Receive(rsa *RawAny, from unsafe.Pointer, n uint32) {
	copy(unsafe.Slice((*byte)(unsafe.Pointer(rsa)), unsafe.Sizeof(*rsa)), unsafe.Slice((*byte)(from), n))
}

// Decode reads rsa as the type its family names.
func Decode(rsa *RawAny) any {
	switch rsa.Addr.Family {
	case FamilyInet4:
		pp := (*RawInet4)(unsafe.Pointer(rsa))
		sa := new(Inet4)
		p := (*[2]byte)(unsafe.Pointer(&pp.Port))
		sa.Port = int(p[0])<<8 + int(p[1])
		sa.Addr = pp.Addr

		return sa
	case FamilyUnix:
		pp := (*RawUnix)(unsafe.Pointer(rsa))

		if pp.Path[0] == 0 {
			pp.Path[0] = '@'
		}

		n := 0

		for n < len(pp.Path) && pp.Path[n] != 0 {
			n++
		}

		return &Unix{Name: string(unsafe.Slice((*byte)(unsafe.Pointer(&pp.Path[0])), n))}
	case FamilyService:
		pp := (*RawService)(unsafe.Pointer(rsa))

		return &Service{Id: pp.Id, Name: string(pp.Name[:5])}
	}

	return nil
}

// Luid and Privileges are windows' TOKEN_PRIVILEGES: a count, and as many elements as it says.
type Luid struct {
	Low, High uint32
	Attr      uint32
}

type Privileges struct {
	Count uint32
	First [1]Luid
}

func (p *Privileges) All() []Luid {
	return unsafe.Slice(&p.First[0], p.Count)
}

func View(b []byte) *Privileges {
	return (*Privileges)(unsafe.Pointer(&b[0]))
}

// Record has every use of an array as a whole.
type Record struct {
	Id   uint32
	Key  [4]uint32
	Name [8]byte
}

func Bytes(r *Record) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(r)), unsafe.Sizeof(*r))
}

func (r *Record) SetKey(k [4]uint32)        { r.Key = k }
func (r *Record) GetKey() [4]uint32         { return r.Key }
func (r Record) Renamed(n [8]byte) Record   { r.Name = n; return r }
func (r *Record) KeyPointer() *uint32       { return &r.Key[1] }
func (r *Record) KeySlice() []uint32        { return r.Key[1:3] }
func (r *Record) NameWord() *uint64         { return (*uint64)(unsafe.Pointer(&r.Name)) }
func (r *Record) SameKey(other Record) bool { return r.Key == other.Key }

func Make(id uint32, key [4]uint32, name [8]byte) Record {
	return Record{Id: id, Key: key, Name: name}
}

func From(r *Record) Record {
	return Record{r.Id + 1, r.Key, r.Name}
}

func Split() ([4]uint32, error) {
	return [4]uint32{9, 8, 7, 6}, nil
}

// Fill stores a call's result beside an error.
func (r *Record) Fill() (err error) {
	r.Key, err = Split()
	return
}

// Exchange swaps the arrays of two records, and one of them with a variable.
func Exchange(a, b *Record, k [4]uint32) [4]uint32 {
	a.Key, b.Key = b.Key, a.Key
	a.Key, k = k, a.Key

	return k
}
