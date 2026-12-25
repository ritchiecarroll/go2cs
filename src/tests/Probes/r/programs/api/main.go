package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/cel-go/cel"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/version"
	"k8s.io/apiserver/pkg/admission"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/cel/environment"
)

type deny struct{ *admission.Handler }

func (d *deny) Validate(ctx context.Context, a admission.Attributes, o admission.ObjectInterfaces) error {
	if a.GetName() == "bad" {
		return admission.NewForbidden(a, errors.New("name is bad"))
	}
	return nil
}

func main() {
	set := environment.MustBaseEnvSet(version.MajorMinor(1, 34))
	set, err := set.Extend(environment.VersionedOptions{
		IntroducedVersion: version.MajorMinor(1, 30),
		EnvOptions:        []cel.EnvOption{cel.Variable("n", cel.IntType), cel.Variable("s", cel.StringType)},
	})
	if err != nil {
		fmt.Println("extend:", err)
		return
	}
	env := set.StoredExpressionsEnv()
	for _, e := range []string{
		`n * 2 + 1`,
		`s.split(",").map(x, x + "!").join("-")`,
		`[3, 1, 2].isSorted() ? "sorted" : "not sorted"`,
		`quantity("1Gi").isGreaterThan(quantity("500Mi"))`,
		`ip("10.0.0.1").family()`,
		`s.find("[b-c]+")`,
		`url("https://example.com:80/a?b=c").getHost()`,
		`n + s`,
	} {
		ast, iss := env.Compile(e)
		if iss.Err() != nil {
			fmt.Println(e, "=> compile:", iss.Err())
			continue
		}
		prg, err := env.Program(ast)
		if err != nil {
			fmt.Println(e, "=> program:", err)
			continue
		}
		v, _, err := prg.Eval(map[string]any{"n": 20, "s": "a,bc,d"})
		fmt.Println(e, "=>", v, err, ast.OutputType())
	}

	chain := admission.NewChainHandler(&deny{admission.NewHandler(admission.Create)})
	for _, name := range []string{"good", "bad"} {
		a := admission.NewAttributesRecord(nil, nil, schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}, "default", name,
			schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}, "", admission.Create, nil, false, &user.DefaultInfo{Name: "ann"})
		fmt.Println(name, chain.Handles(admission.Create), chain.Handles(admission.Delete), chain.Validate(context.Background(), a, nil))
	}
}
