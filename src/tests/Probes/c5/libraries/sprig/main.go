package main

import (
	"fmt"

	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
)

type item struct {
	Name string
	Tags []string
	N    int
}

func main() {
	data := map[string]any{"Name": "  John Q Public ", "Items": []item{{"a", []string{"x", "y"}, 3}, {"b", nil, 1}}, "M": map[string]any{"z": 1, "a": "two", "n": map[string]any{"k": "v"}}, "Nil": nil, "F": 1.75}
	for i, t := range []string{
		`Hello {{.Name | trim | lower}} {{ .Name | trim | initials }} {{ "hello!" | upper | repeat 2 }}`,
		`{{ list 1 2 3 | join "-" }} {{ list 3 1 2 | sortAlpha }} {{ until 5 }} {{ untilStep 3 6 2 }} {{ seq 1 2 7 }}`,
		`{{ dict "a" 1 "b" (list 1 2) | toJson }} {{ .M | toPrettyJson }} {{ keys .M | sortAlpha }} {{ dig "n" "k" "none" .M }} {{ get .M "a" }} {{ hasKey .M "q" }}`,
		`{{ add 1 2 3 }} {{ sub 5 2 }} {{ div 7 2 }} {{ mod 7 3 }} {{ mul 2 3 4 }} {{ max 1 5 3 }} {{ min 4 2 }} {{ floor 3.99 }} {{ ceil 3.01 }} {{ round 3.14159 3 }} {{ addf 1.5 2 }} {{ mulf .F 2 }} {{ divf 10 4 }}`,
		`{{ default "foo" .Nil }} {{ empty 0 }} {{ coalesce 0 "" 7 }} {{ ternary "y" "n" true }} {{ all 1 2 "" }} {{ any 0 "" 3 }}`,
		`{{ "FirstName" | snakecase }} {{ "http_server" | camelcase }} {{ "FirstName" | kebabcase }} {{ "Hello World" | swapcase }} {{ "a b" | title }} {{ "hello" | trunc 3 }} {{ "hello world" | abbrev 8 }} {{ wrap 5 "aaa bbb ccc" | quote }} {{ squote "x" }} {{ cat "a" 1 true }} {{ nospace " a b " }} {{ substr 1 3 "hello" }}`,
		`{{ "a,b,c" | splitList "," }} {{ (split "$" "foo$bar").\_1 }}`,
		`{{ regexMatch "^[a-z]+$" "abc" }} {{ regexFindAll "[2468]" "123456789" -1 }} {{ regexReplaceAll "a(x*)b" "-ab-axxb-" "${1}W" }} {{ regexSplit "z+" "pizza" -1 }}`,
		`{{ "hi" | b64enc }} {{ "aGk=" | b64dec }} {{ "hello" | sha256sum }} {{ "hello" | sha1sum }} {{ "hello" | adler32sum }} {{ "hello" | b32enc }}`,
		`{{ semver "1.2.3-alpha.1+123" }} {{ semverCompare "^1.2.0" "1.2.3" }} {{ semverCompare ">=2" "1.9.9" }}`,
		`{{ range $i, $x := .Items }}{{ $i }}:{{ $x.Name }}{{ with $x.Tags }}{{ first . }}{{ last . }}{{ else }}-{{ end }}{{ if gt $x.N 2 }}!{{ end }} {{ end }}{{ len .Items }}`,
		`{{ $a := list 1 2 3 4 }}{{ rest $a }} {{ initial $a }} {{ append $a 5 }} {{ prepend $a 0 }} {{ reverse $a }} {{ uniq (list 1 1 2) }} {{ without $a 2 }} {{ has 3 $a }} {{ slice $a 1 3 }} {{ concat $a (list 9) }} {{ chunk 3 $a }} {{ compact (list 0 1 "") }}`,
		`{{ $d := dict "x" 1 }}{{ $_ := set $d "y" 2 }}{{ $d }} {{ merge (dict "a" 1) (dict "a" 2 "b" 3) }} {{ mergeOverwrite (dict "a" 1) (dict "a" 2) }} {{ pick .M "a" }} {{ omit .M "n" }} {{ values (dict "q" 1) }} {{ pluck "x" $d (dict "x" 5) }} {{ deepCopy $d | len }}`,
		`{{ kindOf .Items }} {{ typeOf .Items }} {{ kindIs "map" .M }} {{ typeIs "string" "x" }} {{ typeOf 1.5 }} {{ deepEqual (list 1) (list 1) }}`,
		`{{ date "2006-01-02" (toDate "2006-01-02" "2026-12-24") }} {{ duration 3661 }} {{ durationRound "2h10m5s" }} {{ dateModify "-1.5h" (toDate "2006-01-02 15:04" "2026-12-24 12:00") | date "15:04" }}`,
		`{{ atoi "42" }} {{ int64 "7" }} {{ toString 1.5 }} {{ toStrings (list 1 "a") }} {{ toDecimal "0777" }} {{ int 3.9 }} {{ float64 "1.25" }} {{ plural "one" "many" 2 }}`,
		"{{ indent 2 \"a\\nb\" }}|{{ nindent 1 \"c\" }}|{{ \"a-b\" | replace \"-\" \"+\" }}|{{ contains \"at\" \"cat\" }}|{{ hasPrefix \"c\" \"cat\" }}|{{ trimSuffix \"-\" \"h-\" }}|{{ trimAll \"$\" \"$5$\" }}",
		`{{ base "a/b.txt" }} {{ ext "a/b.txt" }} {{ dir "a/b" }} {{ clean "a/../b" }} {{ isAbs "/a" }} {{ urlParse "http://u:p@h:80/p?q=1#f" | toJson }} {{ uuidv5 }}`,
		`{{ fail "stop here" }}`, `{{ required "x" }}`, `{{ index .Items 5 }}`, `{{ .M.n.k | upper }} {{ .Missing.x }}`, `{{ first (list) }} {{ mustFirst 5 }}`,
	} {
		tpl, err := template.New(fmt.Sprint("t", i)).Funcs(sprig.FuncMap()).Parse(t)
		if err != nil {
			fmt.Println(i, "parse:", err)
			continue
		}
		var sb strings.Builder
		if err := tpl.Execute(&sb, data); err != nil {
			fmt.Printf("%d %q error: %v\n", i, sb.String(), err)
			continue
		}
		fmt.Println(i, sb.String())
	}
}
