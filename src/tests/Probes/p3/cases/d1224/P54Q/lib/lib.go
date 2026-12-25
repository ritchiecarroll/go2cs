package lib

type Object struct{ N int }

func (o *Object) Bump() int { o.N++; return o.N }

type Str = string

// a field named like the type parameter, an exported one of nearly that name, a package type of nearly that name
type In[in any] struct {
	in  in
	In  []in
	out *Object
}

func NewIn[in any](v in) *In[in] { return &In[in]{in: v, In: []in{v}, out: &Object{}} }

func (i *In[in]) Get() in { return i.in }
func (i *In[in]) Set(v in) *In[in] {
	i.in = v
	i.In = append(i.In, v)
	i.out.Bump()
	return i
}
func (i *In[in]) Count() int { return i.out.N }

// a type parameter named string beside Go's string
type String[string any] struct {
	string string
	S      Str
}

func (s String[string]) Both() (string, Str) { return s.string, s.S }
func (s *String[string]) Put(v string, t Str) {
	s.string = v
	s.S = t
	s.string, s.S = v, t+"!"
}

func MakeString[string any](v string, t Str) String[string] { return String[string]{string: v, S: t} }
