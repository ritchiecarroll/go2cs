package lib

type inner struct{ id int }
type Holder struct{ inner }
type Deep struct{ Holder }
type DefHolder Holder
type Plain struct{ id int }

func NewHolder(n int) Holder       { return Holder{inner{n}} }
func NewDeep(n int) Deep           { return Deep{Holder{inner{n}}} }
func NewDefHolder(n int) DefHolder { return DefHolder{inner{n}} }
func NewPlain(n int) Plain         { return Plain{n} }
func (h Holder) Get() int          { return h.id }
func (d Deep) Get() int            { return d.id }
func (p Plain) Get() int           { return p.id }
func GetDef(d DefHolder) int       { return d.id }
