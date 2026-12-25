package object

type Object struct{ object string }
func New() Object { return Object{"o"} }
func (o Object) Object() string { return o.object }
