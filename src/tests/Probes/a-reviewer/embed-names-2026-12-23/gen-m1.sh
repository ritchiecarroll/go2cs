# usage: gen-m1.sh outdir -- module m1: a builtin embedded in packages whose path has a segment of the builtin's C# name
O="$1"; mkdir -p "$O"; printf 'module m1\n\ngo 1.24\n' > "$O/go.mod"
# seg|go type|value literal|pointer embed allowed
while IFS='|' read -r seg typ val ptr; do
  for variant in only use full; do
    d="$O/$seg/$variant"; mkdir -p "$d"
    {
      echo "package $variant"
      echo
      [ "$typ" = error ] && [ "$variant" != only ] && printf 'import "errors"\n\n'
      echo "type V struct{ $typ }"
      [ "$ptr" = y ] && echo "type P struct{ *$typ }"
      if [ "$variant" != only ]; then
        echo
        echo "func MakeV() V { return V{$val} }"
        echo "func (v V) Show() bool { return v.$typ == v.$typ }"
      fi
      if [ "$variant" = full ]; then
        echo "func (v V) Raw() $typ { return v.$typ }"
      fi
    } > "$d/$variant.go"
  done
done <<'EOF'
error|error|errors.New("e")|n
string|string|"s"|y
any|any|7|n
rune|rune|'x'|y
uintptr|uintptr|7|y
bool|bool|true|y
nint|int|7|y
float64|float64|1.5|y
EOF
# a sibling of the `error` segment: its namespace has the child namespace `error` once it imports a package under it
mkdir -p "$O/side"
cat > "$O/side/side.go" <<'EOF'
package side

import (
	"errors"

	"m1/error/only"
)

type W struct {
	error
	only.V
}

func Make() W { return W{error: errors.New("side")} }
func (w W) Msg() int { return len(w.error.Error()) }
EOF
