// cfg: viper, mapstructure, validator, hcl with cty, sqlx with squirrel (no database), beside Go.
package main

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/spf13/viper"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
)

type Server struct {
	Host    string        `mapstructure:"host" validate:"required,hostname"`
	Port    int           `mapstructure:"port" validate:"gte=1,lte=65535"`
	Timeout time.Duration `mapstructure:"timeout"`
	Tags    []string      `mapstructure:"tags" validate:"dive,min=2"`
	Limits  map[string]int
	TLS     *struct {
		Cert string `validate:"required_with=Key"`
		Key  string
	}
}

type User struct {
	Name  string `validate:"required,min=3,alphanum"`
	Email string `validate:"required,email"`
	Age   uint8  `validate:"gte=18,lt=130"`
	Pass  string `validate:"required"`
	Again string `validate:"eqfield=Pass"`
	Role  string `validate:"oneof=admin user"`
	URL   string `validate:"omitempty,url"`
}

type Conf struct {
	Name  string    `hcl:"name"`
	Count int       `hcl:"count,optional"`
	Svc   []Service `hcl:"service,block"`
}

type Service struct {
	Kind string         `hcl:"kind,label"`
	Name string         `hcl:"name,label"`
	Addr string         `hcl:"addr"`
	Env  map[string]int `hcl:"env,optional"`
}

func main() {
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetDefault("server.port", 80)
	v.SetEnvPrefix("APP")
	fmt.Println(v.ReadConfig(strings.NewReader("server:\n  host: example.org\n  timeout: 1m30s\n  tags: [aa, b]\n  limits: {x: 1, y: 2}\nlist:\n  - a: 1\n  - a: 2\n")))
	keys := v.AllKeys()
	sort.Strings(keys)
	fmt.Println(keys, v.GetString("server.host"), v.GetInt("server.port"), v.GetDuration("server.timeout"), v.GetStringSlice("server.tags"), v.IsSet("nope"), v.Get("list"))
	var s Server
	fmt.Println(v.UnmarshalKey("server", &s), s.Host, s.Port, s.Timeout, s.Tags, s.Limits)
	v.Set("server.port", "8080")
	fmt.Println(v.Sub("server").GetInt("port"), v.InConfig("server"))

	validate := validator.New(validator.WithRequiredStructEnabled())
	for _, x := range []any{s, User{"ab", "nope", 5, "p", "q", "root", ":"}, User{"abcd", "a@b.co", 30, "p", "p", "user", "http://x"}} {
		err := validate.Struct(x)
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			for _, fe := range ve {
				fmt.Println(fe.Namespace(), fe.Tag(), fe.Param(), fe.Kind(), fe.Value(), fe)
			}
		} else {
			fmt.Println("valid", err)
		}
	}
	fmt.Println(validate.Var("x", "email"), validate.Var(3, "gt=2"))

	var out struct {
		A int
		B []float64
		C map[string]any
		D time.Time
		E *string `mapstructure:"ee"`
		F struct{ G bool }
		R map[string]any `mapstructure:",remain"`
	}
	var md mapstructure.Metadata
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: &out, Metadata: &md, WeaklyTypedInput: true,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(mapstructure.StringToTimeHookFunc(time.RFC3339), mapstructure.StringToTimeDurationHookFunc())})
	fmt.Println(err)
	fmt.Println(dec.Decode(map[string]any{"a": "42", "b": []any{1, "2.5"}, "c": map[string]any{"k": 1}, "d": "2026-12-24T01:02:03Z", "ee": "s", "f": map[string]any{"g": "true"}, "zz": 9}))
	fmt.Println(out.A, out.B, out.C, out.D, *out.E, out.F, out.R, md.Unused)
	fmt.Println(mapstructure.Decode(map[string]any{"a": "x"}, &out))
	back := map[string]any{}
	fmt.Println(mapstructure.Decode(User{Name: "n", Age: 3}, &back), len(back), back["Name"], reflect.TypeOf(back["Age"]))

	src := "name = \"n-${upper(var.x)}\"\ncount = 1 + 2 * max(3, 4)\nservice \"http\" \"web\" {\n  addr = join(\":\", [\"0\", 80])\n  env = { for k, v in { a = 1, b = 2 } : k => v * 10 if k != \"a\" }\n}\nservice \"tcp\" \"db\" {\n  addr = var.x == \"q\" ? \"yes\" : \"no\"\n}\n"
	f, diags := hclsyntax.ParseConfig([]byte(src), "c.hcl", hcl.InitialPos)
	fmt.Println(diags)
	ctx := &hcl.EvalContext{Variables: map[string]cty.Value{"var": cty.ObjectVal(map[string]cty.Value{"x": cty.StringVal("q")})},
		Functions: map[string]function.Function{"upper": stdlib.UpperFunc, "max": stdlib.MaxFunc, "join": stdlib.JoinFunc}}
	var c Conf
	fmt.Println(gohcl.DecodeBody(f.Body, ctx, &c), c)
	for _, bad := range []string{"a = ", "a = 1\na = 2\n", "b {\n", "name = undefined.x\n", "count = \"x\"\nname = 1\nzip = 2\n"} {
		f, diags := hclsyntax.ParseConfig([]byte(bad), "b.hcl", hcl.InitialPos)
		if !diags.HasErrors() {
			var c Conf
			diags = gohcl.DecodeBody(f.Body, ctx, &c)
		}
		for _, d := range diags {
			fmt.Println(d.Summary, "|", d.Detail, "|", d.Subject)
		}
	}
	w := hclwrite.NewEmptyFile()
	w.Body().SetAttributeValue("z", cty.ListVal([]cty.Value{cty.NumberIntVal(1), cty.NumberIntVal(2)}))
	w.Body().AppendNewBlock("blk", []string{"l"}).Body().SetAttributeValue("s", cty.StringVal("a\"b"))
	fmt.Println(string(w.Bytes()), string(hclwrite.Format([]byte("a=1\nbbb   =2\n"))))
	val := cty.ObjectVal(map[string]cty.Value{"n": cty.NumberFloatVal(1.5), "l": cty.SetVal([]cty.Value{cty.True}), "u": cty.UnknownVal(cty.String), "z": cty.NullVal(cty.Bool)})
	fmt.Println(val.GoString(), val.Type().FriendlyName(), val.IsWhollyKnown())

	q, args, err := sq.Select("a", "COUNT(*) AS n").From("t").LeftJoin("u USING (id)").Where(sq.Eq{"x": []int{1, 2}, "y": nil}).Where(sq.Or{sq.Gt{"z": 3}, sq.Like{"w": "%q%"}}).
		GroupBy("a").Having("COUNT(*) > ?", 5).OrderBy("a DESC").Limit(10).Offset(20).PlaceholderFormat(sq.Dollar).ToSql()
	fmt.Println(q, args, err)
	q, args, err = sq.Insert("t").Columns("a", "b").Values(1, sq.Expr("NOW()")).Values("x", nil).Suffix("RETURNING id").ToSql()
	fmt.Println(q, args, err)
	q, args, err = sq.Update("t").SetMap(map[string]any{"b": 2, "a": sq.Expr("a + ?", 1)}).Where("id = ?", 7).ToSql()
	fmt.Println(q, args, err)
	fmt.Println(sq.Delete("t").Where(sq.And{sq.NotEq{"a": 1}, sq.Expr("b IN (?)", sq.Select("c").From("d"))}).ToSql())
}
