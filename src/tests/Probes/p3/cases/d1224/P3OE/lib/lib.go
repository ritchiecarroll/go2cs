package lib

func Ptr() any               { return &struct{ X int }{1} }
func Ask(a any) bool         { _, ok := a.(*struct{ X int }); return ok }
func Rows() *struct{ R int } { return &struct{ R int }{2} }
func AskRows(a any) bool     { _, ok := a.(*struct{ R int }); return ok }

var Pub = &struct{ P int }{3}
var Val = struct{ V int }{4}

func AskPub(a any) bool { _, ok := a.(*struct{ P int }); return ok }
func AskVal(a any) bool { _, ok := a.(*struct{ V int }); return ok }

type Holder struct{ F *struct{ H int } }

func NewHolder() Holder    { return Holder{&struct{ H int }{5}} }
func AskHolder(a any) bool { _, ok := a.(*struct{ H int }); return ok }

func Own() bool {
	_, ok := Ptr().(*struct{ X int })
	return ok
}
