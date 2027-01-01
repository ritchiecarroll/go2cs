namespace go;

using fmt = fmt_package;
using ast = global::go.go.ast_package;
using parser = global::go.go.parser_package;
using lib = SlicesOfPointersToGenerics.lib_package;
using SlicesOfPointersToGenerics;
using System.Runtime.CompilerServices;
using global::go.go;

partial class main_package {

partial struct p {
    public @string N;
    internal Action on;
}

internal static partial @string Name(this ref p x) {
    if (x.on != nil) {
        x.on();
    }
    return x.N;
}

partial struct v {
    public @string N;
}

internal static @string Name(this v x) { return x.N; }

partial struct opts {
    public Action F;
}

internal static partial void Run(this opts o) { o.F(); }

internal static slice<ж<p>> shared;

internal static void change() { shared[0] = Ꮡ(new p(N: "changed")); }

internal static partial @string concrete<T, TΔNamer>(slice<T> xs, opts o)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    o.Run();
    return TΔNamer.Name(xs[0]);
}

internal static partial @string declared<T, TΔNamer>(slice<T> xs)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    change();
    return TΔNamer.Name(xs[0]);
}

internal static partial @string element<T, TΔNamer>(params variadic<T> xsʗp)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    var xs = xsʗp.sslice();

    _ = TΔNamer.Name(xs[1]);
    return TΔNamer.Name(xs[0]);
}

internal static partial @string handed<T, TΔNamer>(slice<T> xs, Action f)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    call(f);
    return TΔNamer.Name(xs[0]);
}

internal static partial void call(Action f) { f(); }
internal static partial @string waits<T, TΔNamer>(slice<T> xs, channel<bool> go1, channel<bool> done)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    go1.ᐸꟷ(true);
    ᐸꟷ(done);
    return TΔNamer.Name(xs[0]);
}
internal static partial @string /*s*/ deferred<T, TΔNamer>(slice<T> xs, Action f)
    where TΔNamer : struct, lib.NamerΔshape<T> { @string s = default; GoFrame ᒐ = default; try
{
    var xsʗ1 = xs;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferred[...].func1")] () => {
        s = TΔNamer.Name(xsʗ1[0]);
    }, ref ᒐ);
    defer(f, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static Func<@string> keeps<T, TΔNamer>(slice<T> xs)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    var xsʗ1 = xs;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("keeps[...].func1")] () => TΔNamer.Name(xsʗ1[0]);
}

partial struct visitor {
    internal ж<ast.BlockStmt> list;
}

internal static ast.Visitor Visit(this visitor w, ast.Node n) {
    var (id, ok) = n._<ж<ast.Ident>>(ᐧ); if (ok) {
        fmt.Print(id.Name, " ");
        if (id.Name == "a"u8) {
            var evalᴛ1 = ast.NewIdent("inserted");
            w.list.List[1] = new ast.ExprStmtжStmt(Ꮡ(new ast.ExprStmt(X: new ast.IdentжExpr(evalᴛ1))));
        }
    }
    return w;
}

internal static partial void main() {
    [GoFunc("main.func1")] (slice<ж<p>>, Action) fresh() {
        var sΔ1 = slice<ж<p>>([Ꮡ(new p(N: "x")), Ꮡ(new p(N: "y"))]);
        var sʗ1 = sΔ1;
        return (sΔ1, [GoFunc("main.func1.1")] () => {
            sʗ1[0] = Ꮡ(new p(N: "z"));
        });
    }
    ref var f = ref heap<Action>(out var Ꮡf);
    (var s, f) = fresh();
    fmt.Println(lib.Apply<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, f));
    (s, f) = fresh();
    fmt.Println(lib.ApplyV<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(f, s.ꓸꓸꓸ));
    (s, f) = fresh();
    fmt.Println(concrete<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, new opts(f)));
    (shared, _) = fresh();
    fmt.Println(declared<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(shared));
    (s, f) = fresh();
    s[1].on = f;
    fmt.Println(element<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s.ꓸꓸꓸ));
    (s, f) = fresh();
    fmt.Println(handed<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, f));
    (s, f) = fresh();
    var (a, b) = (new channel<bool>(0), new channel<bool>(0));
    var aʗ1 = a;
    var bʗ1 = b;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        ᐸꟷ(aʗ1);
        Ꮡf.ValueSlot();
        bʗ1.ᐸꟷ(true);
    });
    fmt.Println(waits<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, a, b));
    (s, f) = fresh();
    fmt.Println(deferred<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, f));
    (s, f) = fresh();
    var k = keeps<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s);
    f();
    fmt.Println(k());
    (s, _) = fresh();
    var sʗ2 = s;
    fmt.Println(lib.Each<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s, [GoFunc("main.func3")] (lib.Namer n) => {
        sʗ2[1] = Ꮡ(new p(N: "w"));
    }));
    lib.Rev<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s.ꓸꓸꓸ);
    var evalᴛ1 = lib.Len<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(s);
    var evalᴛ2 = lib.Len<v, lib.NamerΔshapeDyn<v>>(slice<v>([new("abc")]));
    var evalᴛ3 = lib.Len<lib.Namer, lib.NamerΔshapeOf<lib.Namer>>(slice<lib.Namer>([new v("a"), new pжNamer(s[0])]));
    var evalᴛ4 = lib.Len<ж<p>, lib.NamerΔshapeDyn<ж<p>>>(default);
    fmt.Println(s[0].N, s[1].N, evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4);
    fmt.Println(lib.Apply<v, lib.NamerΔshapeDyn<v>>(slice<v>([new("v")]), [GoFunc("main.func4")] () => {
    }), element<v, lib.NamerΔshapeDyn<v>>(new v("1"), new v("2")));

    var (e, err) = parser.ParseExpr("func() { a; b; c }");
    if (err != nil) {
        throw panic(err);
    }
    var body = e._<ast.Expr, ж<ast.FuncLit>>().Body;
    ast.Walk(new visitor(body), new ast.BlockStmtжNode(body));
    fmt.Println();
    var (fields, _) = parser.ParseExpr("func(m, n int, o string)");
    var fieldsʗ1 = fields;
    ast.Inspect(fields, [GoFunc("main.func5")] (ast.Node n) => {
        {
            var (fl, ok) = n._<ж<ast.Field>>(ᐧ); if (ok && len(fl.Names) == 2) {
                fmt.Print(fl.Names[0].OrTypedNil(), " ");
            }
        }
        {
            var (id, ok) = n._<ж<ast.Ident>>(ᐧ); if (ok && id.Name == "m"u8) {
                var evalᴛ5 = ast.NewIdent("new");
                fieldsʗ1._<ast.Expr, ж<ast.FuncType>>().Params.List[0].Names[1] = evalᴛ5;
            }
        }
        {
            var (id, ok) = n._<ж<ast.Ident>>(ᐧ); if (ok) {
                fmt.Print(id.Name, " ");
            }
        }
        return true;
    });
    fmt.Println();

    values();
    errorsToo();
}

} // end main_package
