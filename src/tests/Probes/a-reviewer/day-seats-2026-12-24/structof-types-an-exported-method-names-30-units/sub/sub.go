// Package sub hands out values whose types are unexported and are not plain structs: a named slice, a generic struct,
// and containers of them. Wide is exported and has methods that take and return them.
package sub

type hidden struct {
	N int
	S string
}
type hiddenList []hidden
type box[T any] struct{ V T }
type Box[T any] struct{ V T }

type Wide struct{ N int }

func (w Wide) Get() int               { return w.N }
func (w Wide) List() hiddenList       { return hiddenList{{w.N, "w"}} }
func (w Wide) Count(l hiddenList) int { return len(l) + w.N }
func (w Wide) Boxed() box[int]        { return box[int]{w.N} }

func List() any        { return hiddenList{{9, "i"}} }
func ListOfLists() any { return []hiddenList{{{1, "a"}}} }
func MapOfList() any   { return map[string]hiddenList{"k": {{2, "b"}}} }
func PtrList() any     { l := hiddenList{{3, "c"}}; return &l }
func FuncList() any    { return func(l hiddenList) box[int] { return box[int]{len(l)} } }
func ChanBox() any     { c := make(chan box[int], 1); c <- box[int]{4}; return c }
func ArrList() any     { return [2]hiddenList{{{5, "e"}}, nil} }
func BoxOfList() any   { return Box[hiddenList]{hiddenList{{6, "f"}}} }
func BoxOfBox() any    { return Box[box[string]]{box[string]{"g"}} }
func PtrPtrBox() any   { b := &box[int]{7}; return &b }
func Deep() any        { return map[string][]*box[hiddenList]{"k": {{hiddenList{{8, "h"}}}}} }
func IntBox() any      { return box[int]{10} }
