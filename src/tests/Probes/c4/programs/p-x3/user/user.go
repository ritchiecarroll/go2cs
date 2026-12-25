package user

type user struct{ name string }
type User = user
type Users []user

var Default = New("def")

func New(n string) *user         { return &user{n} }
func (u user) Name() string      { return u.name }
func (u *user) Rename(n string)  { u.name = n }
func (u Users) Len() int         { return len(u) * 10 }
func All() Users                 { return Users{{"a"}, {"b"}} }
