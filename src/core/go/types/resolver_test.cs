// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.go;

using fmt = fmt_package;
using ast = global::go.go.ast_package;
using token = global::go.go.token_package;
using testenv = global::go.@internal.testenv_package;
using slices = slices_package;
using testing = testing_package;
using static global::go.go.types_package;
using global::go.@internal;
using global::go.go;
using static global::go.go.types_internal_test_package;
using types = global::go.go.types_package;

partial class types_test_package {

partial struct resolveTestImporter {
    internal ж<token.FileSet> fset;
    internal types.ImporterFrom importer;
    internal map<@string, bool> imported;
}

internal static (ж<types.Package>, error) Import⁔(/*this*/ ref resolveTestImporter imp, @string _) {
    throw panic("should not be called");
}

internal static (ж<types.Package>, error) ImportFrom⁔(/*this*/ ref resolveTestImporter imp, @string path, @string srcDir, types.ImportMode mode) {
    if (mode != 0) {
        throw panic("mode must be 0");
    }
    if (imp.importer == nil) {
        imp.importer = defaultImporter(fset)._<ImporterFrom>();
        imp.imported = new map<@string, bool>();
    }
    var (pkg, err) = imp.importer.ImportFrom(path, srcDir, mode);
    if (err != nil) {
        return (default, err);
    }
    imp.imported[path] = true;
    return (pkg, default);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string testResolveIdentsˢ => ref testResolveIdentsˢᵇ;
private static readonly @string testResolveIdentsˢᵇ = "testResolveIdents"u8;
internal static ref readonly @string mutexStringerErrorˢ => ref mutexStringerErrorˢᵇ;
private static readonly @string mutexStringerErrorˢᵇ = "[Mutex Stringer error]"u8;

public static void TestResolveIdents(ж<testing.T> t) {
    var filesᴷ = new stackAppend<ж<ast.File>>();

    testenv.MustHaveGoBuild(new types_test_package.testing_TжTB(t));

    var sources = slice<@string>([
        """

		package p
		import "fmt"
		import "math"
		const pi = math.Pi
		func sin(x float64) float64 {
			return math.Sin(x)
		}
		var Println = fmt.Println
		
"""u8.Raw(),
        """

		package p
		import "fmt"
		type errorStringer struct { fmt.Stringer; error }
		func f() string {
			_ = "foo"
			return fmt.Sprintf("%d", g())
		}
		func g() (x int) { return }
		
"""u8.Raw(),
        """

		package p
		import . "go/parser"
		import "sync"
		func h() Mode { return ImportsOnly }
		var _, x int = 1, 2
		func init() {}
		type T struct{ *sync.Mutex; a, b, c int}
		type I interface{ m() }
		var _ = T{a: 1, b: 2, c: 3}
		func (_ T) m() {}
		func (T) _() {}
		var i I
		var _ = i.m
		func _(s []int) { for i, x := range s { _, _ = i, x } }
		func _(x interface{}) {
			switch x := x.(type) {
			case int:
				_ = x
			}
			switch {} // implicit 'true' tag
		}
		
"""u8.Raw(),
        """

		package p
		type S struct{}
		func (T) _() {}
		func (T) _() {}
		
"""u8.Raw(),
        """

		package p
		func _() {
		L0:
		L1:
			goto L0
			for {
				goto L1
			}
			if true {
				goto L2
			}
		L2:
		}
		
"""u8.Raw()
    ]);

    var pkgnames = slice<@string>([
        "fmt",
        "math"
    ]);

    // parse package files
    var fset = token.NewFileSet();
    slice<ж<ast.File>> files = default;
    foreach (var (_, src) in range(sources)) {
        files = append(filesᴷ, files, mustParse(fset, src));
    }

    // resolve and type-check package AST
    var importer = Ꮡ(new resolveTestImporter(fset: fset));
    ref var conf = ref heap<types.Config>(new Config(Importer: new types_test_package.resolveTestImporterжImporter(importer)), out var Ꮡconf);
    var uses = new map<ж<ast.Ident>, types.Object>();
    var defs = new map<ж<ast.Ident>, types.Object>();
    var (_, err) = Ꮡconf.Check(testResolveIdentsˢ, fset, files, Ꮡ(new Info(Defs: defs, Uses: uses)));
    if (err != nil) {
        t.Fatal(err);
    }

    // check that all packages were imported
    foreach (var (_, name) in range(pkgnames)) {
        if (!importer.imported[name]) {
            t.Errorf("package %s not imported", name);
        }
    }

    // check that qualified identifiers are resolved
    foreach (var (_, f) in range(files)) {
        var fsetʗ1 = fset;
        var usesʗ1 = uses;
        ast.Inspect(new ast.FileжNode(f), [GoFunc("TestResolveIdents.func1")] (ast.Node n) => {
            var (s, ok) = n._<ж<ast.SelectorExpr>>(ᐧ); if (ok) {
                var (x, okΔ1) = s.X._<ж<ast.Ident>>(ᐧ); if (okΔ1) {
                    var obj = usesʗ1[x];
                    if (obj == nil) {
                        var evalᴛ1 = x.Pos();
                        var evalᴛ2 = fsetʗ1.Position(evalᴛ1);
                        t.Errorf("%s: unresolved qualified identifier %s", evalᴛ2, x.Name);
                        return false;
                    }
                    var (_, okΔ2) = obj._<ж<types.PkgName>>(ᐧ); if (okΔ2 && usesʗ1[s.Sel] == nil) {
                        var evalᴛ3 = s.Sel.Pos();
                        var evalᴛ4 = fsetʗ1.Position(evalᴛ3);
                        t.Errorf("%s: unresolved selector %s", evalᴛ4, s.Sel.Name);
                        return false;
                    }
                    return false;
                }
                return true;
            }
            return true;
        });
    }

    foreach (var (id, obj) in uses) {
        if (obj == nil) {
            var evalᴛ5 = id.Pos();
            var evalᴛ6 = fset.Position(evalᴛ5);
            t.Errorf("%s: Uses[%s] == nil", evalᴛ6, id.Name);
        }
    }

    // check that each identifier in the source is found in uses or defs or both
    ref var both = ref heap<slice<@string>>(out var Ꮡboth);
    foreach (var (_, f) in range(files)) {
        var defsʗ1 = defs;
        var fsetʗ2 = fset;
        var usesʗ2 = uses;
        ast.Inspect(new ast.FileжNode(f), [GoFunc("TestResolveIdents.func2")] (ast.Node n) => {
            var (x, ok) = n._<ж<ast.Ident>>(ᐧ); if (ok) {
                nint objects = default;
                if (usesʗ2[x, ꟷ] is (_, true)) {
                    objects |= (nint)(1);
                    delete(usesʗ2, x);
                }
                if (defsʗ1[x, ꟷ] is (_, true)) {
                    objects |= (nint)(2);
                    delete(defsʗ1, x);
                }
                if (objects == 0) {
                    var evalᴛ7 = x.Pos();
                    var evalᴛ8 = fsetʗ2.Position(evalᴛ7);
                    t.Errorf("%s: unresolved identifier %s", evalᴛ8, x.Name);
                } else if (objects == 3) {
                    Ꮡboth.ValueSlot = append(Ꮡboth.ValueSlot, x.Name);
                }
                return false;
            }
            return true;
        });
    }

    // check the expected set of idents that are simultaneously uses and defs
    slices.Sort<slice<@string>, @string>(both);
    @string got = fmt.Sprint(both);
    @string want = mutexStringerErrorˢ; if (got != want) {
        t.Errorf("simultaneous uses/defs = %s, want %s", got, want);
    }

    // any left-over identifiers didn't exist in the source
    foreach (var (x, _) in uses) {
        var evalᴛ9 = x.Pos();
        var evalᴛ10 = fset.Position(evalᴛ9);
        t.Errorf("%s: identifier %s not present in source", evalᴛ10, x.Name);
    }
    foreach (var (x, _) in defs) {
        var evalᴛ11 = x.Pos();
        var evalᴛ12 = fset.Position(evalᴛ11);
        t.Errorf("%s: identifier %s not present in source", evalᴛ12, x.Name);
    }

    // TODO(gri) add tests to check ImplicitObj callbacks
}

} // end types_test_package
