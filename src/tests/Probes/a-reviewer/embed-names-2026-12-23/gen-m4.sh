# usage: gen-m4.sh outdir -- module m4: aliases, local types, generics and a tested package, each under segments named as its types
O="$1"; mkdir -p "$O/lib" "$O/string/error/al" "$O/E/als1" "$O/R/als2" "$O/A/als3" "$O/G/als4" "$O/registry/Reg/als5" "$O/inner/Run_inner/Run/loc2" "$O/inner/Gen_inner/loc3" "$O/Own/Pair/Gen/gen" "$O/registry/storage"
printf 'module m4\n\ngo 1.24\n' > "$O/go.mod"
cat > "$O/lib/lib.go" <<'EOF'
package lib

type Holder struct{ N int }

func (h Holder) Twice() int { return 2 * h.N }

type Gen[T any] struct{ V T }
EOF
# aliases of builtins, under folders named as the builtins
cat > "$O/string/error/al/al.go" <<'EOF'
package al

import "errors"

type MyS = string
type MyE = error

type V struct{ MyS }
type P struct{ *MyS }
type W struct{ MyE }

func Run() (bool, bool, int) {
	v := V{"s"}
	p := P{&v.MyS}
	w := W{errors.New("abc")}
	return v.MyS == *p.MyS, w.MyE != nil, len(w.Error())
}
EOF
# an alias named as a folder of its path: of a builtin, of an own type, of a foreign type, generic
cat > "$O/E/als1/als1.go" <<'EOF'
package als1

import "errors"

type E = error

type T struct{ E }

func Run() int { return len(T{errors.New("four")}.Error()) }
EOF
cat > "$O/R/als2/als2.go" <<'EOF'
package als2

type registry struct{ n int }

type R = registry

type T struct{ R }
type PT struct{ *R }

func Run() (int, int) { return T{R{1}}.n, PT{&R{2}}.n }
EOF
cat > "$O/A/als3/als3.go" <<'EOF'
package als3

import "m4/lib"

type A = lib.Holder

type T struct{ A }
type PT struct{ *A }

func Run() (int, int) { return T{A{1}}.Twice(), PT{&A{2}}.Twice() }
EOF
cat > "$O/G/als4/als4.go" <<'EOF'
package als4

import "m4/lib"

type G[T any] = lib.Gen[T]

type T struct{ G[int] }
type PT struct{ *G[lib.Holder] }

func Run() (int, int) { return T{G[int]{1}}.V, PT{&G[lib.Holder]{lib.Holder{2}}}.V.N }
EOF
# an alias of an own type that is named as a folder; the alias has a folder too
cat > "$O/registry/Reg/als5/als5.go" <<'EOF'
package als5

type registry struct{ n int }

type Reg = registry

type T struct{ Reg }
type PT struct{ *Reg }
type D struct{ registry }

func Run() (int, int, int) { return T{Reg{1}}.n, PT{&Reg{2}}.n, D{registry{3}}.n }
EOF
# local types: in a function, a method of a generic type and a closure
cat > "$O/inner/Run_inner/Run/loc2/loc2.go" <<'EOF'
package loc2

type box[T any] struct{ v T }

type inner struct{ P int }

type top struct{ *inner }

func topP() int { return top{&inner{9}}.P }

func (b box[T]) M() int {
	type inner struct{ K int }
	type o struct{ inner }
	return o{inner{3}}.K
}

func Clo() int {
	f := func() int {
		type inner struct{ K int }
		type o struct{ *inner }
		return o{&inner{5}}.K
	}
	return f()
}

func Run() (int, string, int, int, int) {
	type inner struct{ S string }
	type outer struct {
		*inner
		box[int]
	}
	o := outer{&inner{"local"}, box[int]{7}}
	return o.v, o.S, box[string]{}.M(), Clo(), topP()
}
EOF
cat > "$O/inner/Gen_inner/loc3/loc3.go" <<'EOF'
package loc3

func Gen[T any](t T) T {
	type inner struct{ v T }
	type o struct{ *inner }
	return o{&inner{t}}.v
}

func Run() (int, string) { return Gen(4), Gen("s") }
EOF
# generics: own generics instantiated with foreign and own arguments, foreign generics with own arguments, inside a generic struct
cat > "$O/Own/Pair/Gen/gen/gen.go" <<'EOF'
package gen

import "m4/lib"

type Own[T any] struct{ V T }
type Pair[K comparable, V any] struct {
	k K
	v V
}
type gen struct{ n int }

type X struct {
	Own[lib.Holder]
	*Pair[string, *lib.Holder]
}
type Y[T comparable] struct {
	*Own[T]
	Pair[T, gen]
	*gen
}
type Z1 struct{ lib.Gen[gen] }
type Z2 struct{ *lib.Gen[Own[gen]] }
type Z3[T any] struct{ lib.Gen[Own[T]] }

func Run() (int, int, int, int, int, int, int, string) {
	x := X{Own[lib.Holder]{lib.Holder{1}}, &Pair[string, *lib.Holder]{"k", &lib.Holder{2}}}
	y := Y[int]{&Own[int]{3}, Pair[int, gen]{4, gen{5}}, &gen{6}}
	z1 := Z1{lib.Gen[gen]{gen{7}}}
	z2 := Z2{&lib.Gen[Own[gen]]{Own[gen]{gen{8}}}}
	z3 := Z3[string]{lib.Gen[Own[string]]{Own[string]{"nine"}}}
	return x.Own.V.N, x.v.N, y.Own.V, y.k + y.v.n, y.n, z1.V.n, z2.V.V.n, z3.V.V
}
EOF
# a tested package: own types of the package and of its test files, in the package's test and in the external one
cat > "$O/registry/storage/storage.go" <<'EOF'
package storage

type registry struct{ limit int }

type Repo struct{ *registry }

func New(limit int) *Repo { return &Repo{&registry{limit}} }

func (r *Repo) Limit() int { return r.limit }
EOF
cat > "$O/registry/storage/storage_test.go" <<'EOF'
package storage

import "testing"

type storage struct{ k int }

type wrap struct {
	*registry
	storage
}

type held struct{ registry }

func TestWrap(t *testing.T) {
	w := wrap{&registry{4}, storage{5}}
	h := held{registry{6}}
	if w.limit+w.k+h.limit != 15 {
		t.Fatalf("got %d", w.limit+w.k+h.limit)
	}
}
EOF
cat > "$O/registry/storage/ext_test.go" <<'EOF'
package storage_test

import (
	"testing"

	"m4/registry/storage"
)

type registry struct{ x int }

type m4 struct{ y int }

type ext struct {
	*registry
	m4
	*storage.Repo
}

func TestExt(t *testing.T) {
	e := ext{&registry{1}, m4{2}, storage.New(3)}
	if e.x+e.y+e.Limit() != 6 {
		t.Fatalf("got %d", e.x+e.y+e.Limit())
	}
}
EOF
cat > "$O/main.go" <<'EOF'
package main

import (
	"fmt"

	"m4/Own/Pair/Gen/gen"
	"m4/inner/Run_inner/Run/loc2"
	"m4/registry/Reg/als5"
	"m4/registry/storage"
	"m4/string/error/al"
)

func main() {
	fmt.Println(al.Run())
	fmt.Println(als5.Run())
	fmt.Println(loc2.Run())
	fmt.Println(gen.Run())
	fmt.Println(storage.New(8).Limit())
}
EOF
