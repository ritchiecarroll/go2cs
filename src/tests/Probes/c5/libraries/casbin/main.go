package main

import (
	"fmt"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	stringadapter "github.com/casbin/casbin/v2/persist/string-adapter"
	"github.com/casbin/casbin/v2/util"
)

func enforcer(m, p string) *casbin.Enforcer {
	mm, err := model.NewModelFromString(m)
	if err != nil {
		panic(err)
	}
	e, err := casbin.NewEnforcer(mm, stringadapter.NewAdapter(p))
	if err != nil {
		panic(err)
	}
	return e
}

type sub struct {
	Name string
	Age  int
}

func main() {
	rbac := enforcer("[request_definition]\nr = sub, dom, obj, act\n[policy_definition]\np = sub, dom, obj, act, eft\n[role_definition]\ng = _, _, _\n[policy_effect]\ne = some(where (p.eft == allow)) && !some(where (p.eft == deny))\n[matchers]\nm = g(r.sub, p.sub, r.dom) && r.dom == p.dom && keyMatch2(r.obj, p.obj) && regexMatch(r.act, p.act)\n",
		"p, admin, d1, /data/:id, (GET)|(POST), allow\np, admin, d1, /data/9, GET, deny\np, reader, d2, /x/*, GET, allow\ng, alice, admin, d1\ng, bob, reader, d2\ng, admin, root, d1")
	for _, r := range []string{"alice d1 /data/1 GET", "alice d1 /data/9 GET", "alice d1 /data/1/2 GET", "alice d2 /data/1 GET", "bob d2 /x/y/z GET", "bob d2 /x/y DELETE", "eve d1 /data/1 GET"} {
		f := strings.Fields(r)
		ok, why, err := rbac.EnforceEx(f[0], f[1], f[2], f[3])
		fmt.Println(r, ok, why, err)
	}
	roles, _ := rbac.GetImplicitRolesForUser("alice", "d1")
	perms, _ := rbac.GetImplicitPermissionsForUser("alice", "d1")
	users, _ := rbac.GetUsersForRole("admin", "d1")
	fmt.Println(roles, perms, users)
	fmt.Println(rbac.AddPolicy("eve", "d1", "/data/:id", "GET", "allow"))
	fmt.Println(rbac.AddPolicy("eve", "d1", "/data/:id", "GET", "allow"))
	fmt.Println(rbac.Enforce("eve", "d1", "/data/3", "GET"))
	fmt.Println(rbac.RemoveFilteredPolicy(0, "eve"))
	fmt.Println(rbac.Enforce("eve", "d1", "/data/3", "GET"))
	res, err := rbac.BatchEnforce([][]any{{"alice", "d1", "/data/1", "GET"}, {"bob", "d1", "/data/1", "GET"}})
	fmt.Println(res, err)
	abac := enforcer("[request_definition]\nr = sub, obj, act\n[policy_definition]\np = sub_rule, obj, act\n[policy_effect]\ne = some(where (p.eft == allow))\n[matchers]\nm = eval(p.sub_rule) && r.obj == p.obj && r.act == p.act\n", "p, r.sub.Age > 18 && r.sub.Age < 60, d, read\np, r.sub.Name in ('x'), d, write")
	for _, s := range []sub{{"a", 17}, {"b", 30}, {"x", 5}} {
		r, err := abac.Enforce(s, "d", "read")
		w, err2 := abac.Enforce(s, "d", "write")
		fmt.Println(s, r, err, w, err2)
	}
	_, err = abac.Enforce("only one")
	fmt.Println(err)
	_, err = model.NewModelFromString("[bad")
	fmt.Println(err)
	fmt.Println(util.KeyMatch3("/a/b", "/a/{x}"), util.KeyMatch4("/p/1/c/1", "/p/{id}/c/{id}"), util.KeyMatch4("/p/1/c/2", "/p/{id}/c/{id}"), util.IPMatch("127.0.0.1", "128.0.0.0/1"))
	fmt.Println(util.GlobMatch("/foo/bar", "/foo/*"))
	fmt.Println(rbac.GetPolicy())
}
