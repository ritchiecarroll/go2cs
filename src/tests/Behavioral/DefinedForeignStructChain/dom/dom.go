// Package dom declares types over types over structs, as github.com/traefik/traefik's cognito client does.
package dom

type User struct {
	Name string
	Tags []string
}

func (u User) Hello() string { return "hello " + u.Name }

type Body User
type PostUser Body
type Deep PostUser

type Other User
type OtherBody Other

type Twin struct {
	Name string
	Tags []string
}

type TwinBody Twin

type Alias = PostUser

// Box has a field no other package can name.
type Box struct {
	n    int
	Text string
}

func (b Box) Set(n int) Box { b.n = n; return b }
func (b Box) Get() int      { return b.n }

type BoxOver Box
type BoxOver2 BoxOver

// Grid holds an array: its conversion is a copy.
type Grid struct{ Cells [2]int }

type GridOver Grid
type GridOver2 GridOver

// Nest holds an unnamed struct, which all of its chain shares.
type Nest struct {
	In struct{ A, B int }
}

type NestOver Nest
type NestOver2 NestOver

type Gen[T any] struct{ V T }
type Pair[T any] Gen[T]
type Rival[T any] struct{ V T }

type GenInt Gen[int]
type GenInts GenInt

type Duo[K, V any] struct {
	Key  K
	Vals []V
}
type DuoInt Duo[string, int]
type DuoInts DuoInt
