package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/graphql-go/graphql/language/printer"
)

type product struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Info  string  `json:"info,omitempty"`
	Price float64 `json:"price"`
	Color int
}

func main() {
	products := []product{{1, "Chicha", "drink", 1.99, 0}, {2, "Chaufa", "", 5, 1}, {3, "Té", "x", 0.1, 2}}
	color := graphql.NewEnum(graphql.EnumConfig{Name: "Color", Values: graphql.EnumValueConfigMap{"RED": {Value: 0}, "GREEN": {Value: 1}, "BLUE": {Value: 2, DeprecationReason: "old"}}})
	upper := graphql.NewScalar(graphql.ScalarConfig{Name: "Upper", Serialize: func(v any) any { return strings.ToUpper(fmt.Sprint(v)) }, ParseValue: func(v any) any { return v }, ParseLiteral: func(v ast.Value) any { return v.GetValue() }})
	named := graphql.NewInterface(graphql.InterfaceConfig{Name: "Named", Fields: graphql.Fields{"name": {Type: graphql.String}}})
	pt := graphql.NewObject(graphql.ObjectConfig{Name: "Product", Interfaces: []*graphql.Interface{named}, IsTypeOf: func(p graphql.IsTypeOfParams) bool { return true }, Fields: graphql.FieldsThunk(func() graphql.Fields {
		return graphql.Fields{"id": {Type: graphql.NewNonNull(graphql.Int)}, "name": {Type: graphql.String}, "info": {Type: graphql.String}, "price": {Type: graphql.Float}, "loud": {Type: upper, Resolve: func(p graphql.ResolveParams) (any, error) { return p.Source.(product).Name, nil }},
			"color":  {Type: color, Resolve: func(p graphql.ResolveParams) (any, error) { return p.Source.(product).Color, nil }},
			"broken": {Type: graphql.NewNonNull(graphql.String), Resolve: func(p graphql.ResolveParams) (any, error) { return nil, errors.New("no luck") }}}
	})})
	in := graphql.NewInputObject(graphql.InputObjectConfig{Name: "In", Fields: graphql.InputObjectConfigFieldMap{"name": {Type: graphql.NewNonNull(graphql.String)}, "price": {Type: graphql.Float, DefaultValue: 2.5}, "color": {Type: color}}})
	query := graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"product": {Type: pt, Description: "by id", Args: graphql.FieldConfigArgument{"id": {Type: graphql.Int}}, Resolve: func(p graphql.ResolveParams) (any, error) {
			id, ok := p.Args["id"].(int)
			for _, x := range products {
				if ok && int(x.ID) == id {
					return x, nil
				}
			}
			return nil, nil
		}},
		"list":   {Type: graphql.NewList(pt), Resolve: func(graphql.ResolveParams) (any, error) { return products, nil }},
		"named":  {Type: graphql.NewList(named), Resolve: func(graphql.ResolveParams) (any, error) { return products[:1], nil }},
		"ctx":    {Type: graphql.String, Resolve: func(p graphql.ResolveParams) (any, error) { return p.Context.Value("k"), nil }},
		"panics": {Type: graphql.String, Resolve: func(p graphql.ResolveParams) (any, error) { panic("aaa") }},
		"later":  {Type: graphql.String, Resolve: func(p graphql.ResolveParams) (any, error) { return func() (any, error) { return "thunk", nil }, nil }},
	}})
	mutation := graphql.NewObject(graphql.ObjectConfig{Name: "Mutation", Fields: graphql.Fields{"create": {Type: pt, Args: graphql.FieldConfigArgument{"in": {Type: graphql.NewNonNull(in)}}, Resolve: func(p graphql.ResolveParams) (any, error) {
		m := p.Args["in"].(map[string]any)
		x := product{ID: int64(len(products) + 1), Name: m["name"].(string), Price: m["price"].(float64)}
		if c, ok := m["color"].(int); ok {
			x.Color = c
		}
		products = append(products, x)
		return x, nil
	}}}})
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: query, Mutation: mutation, Types: []graphql.Type{pt}})
	fmt.Println(err)
	for _, q := range []string{`{product(id:1){name,info,price,loud color}}`, `query Q($id: Int = 2, $w: Boolean!) { a: product(id: $id) { ...F id @include(if: $w) name @skip(if: $w) } list { price } } fragment F on Product { name loud }`, `{ named { __typename name ... on Product { id } } ctx later }`, `mutation { create(in: {name: "New", color: GREEN}) { id name price color } }`, `{ product(id: 9) { id } }`, `{ product(id: 1) { broken name } list { id } }`, `{ panics ctx }`, `{ nope product(id: "x") { id } }`, `{ product { `, `{ __schema { queryType { name } } __type(name: "Color") { name kind possibleTypes { name } } }`, `mutation { create(in: {price: 1}) { id } }`, `query ($x: Int!) { product(id: $x) { id } }`} {
		r := graphql.Do(graphql.Params{Schema: schema, RequestString: q, VariableValues: map[string]any{"w": true}, Context: context.WithValue(context.Background(), "k", "ctxval")})
		j, _ := json.Marshal(r)
		fmt.Println(string(j), r.HasErrors())
	}
	doc, err := parser.Parse(parser.ParseParams{Source: "query  Q( $a:[Int!]! = [1,2]){x(y:{k:\"v\\n\",l:$a,e:E,f:1.5e3}) @d(if:true){...on T{b}}}  type A implements B{f(x:Int=1):[String!]!} enum E{A B} union U=A|B input I{a:Int=1}"})
	fmt.Println(printer.Print(doc), err)
	_, err = graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{Name: "bad-name", Fields: graphql.Fields{"x": {Type: graphql.Int}}})})
	fmt.Println(err)
}
