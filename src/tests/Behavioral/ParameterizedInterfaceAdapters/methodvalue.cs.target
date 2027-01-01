namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸжnode = variadic<ж<main_package.node>>;

partial class main_package {

partial interface chain<T> 
    where T : chain<T>{
    bool Is(T _);
    T Next();
}

internal static partial bool sameNode<T>(T x)
    where T : chain<T>
{ return x.Is(x); }

partial struct node {
    internal nint n;
}

internal static bool Is(this ж<node> Ꮡs, ж<node> o) {
    if (o == nil) {
        return Ꮡs == nil;
    }
    return Ꮡs == o;
}

internal static ж<node> Next(this ref node s) { return Ꮡ(new node(s.n + 1)); }
internal static (ж<node>, error) Pick(this ref node s, nint n, ж<node> o) { return (o, default); }

internal static nint Count(this ref node s, params ꓸꓸꓸжnode oʗp) {
    var o = oʗp.sslice();

    return len(o);
}

partial struct nodeEmbeds {
    /*embed*/ internal chain<nodeжchain> chain;
}

partial struct nodeOuter {
    /*embed*/ internal ж<nodeEmbeds> nodeEmbeds;
}

partial struct nodeHolder {
    internal chain<nodeжchain> i;
}

internal static partial chain<nodeжchain> get(this nodeHolder h) {
    fmt.Println("get", ((ж<node>)(h.i.Next())).n);
    return h.i;
}

internal static partial bool askNode(Func<ж<node>, bool> f, ж<node> s) { return f(s); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object noneˢ = (@string)"none"u8;

internal static partial any /*r*/ panicsAt(Action f) { any r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("panicsAt.func1")] () => {
        r = recover();
    }, ref ᒐ);
    f();
    r = noneˢ;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static partial void methodValues() { GoFrame ᒐ = default; try {
    var (s, t) = (Ꮡ(new node(1)), Ꮡ(new node(2)));
    chain<nodeжchain> w = new nodeжchain(s);
    var recvʗ1 = builtin.nonnil(w);
    var f = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ1.Is(p1);
    w = new nodeжchain(t);
    fmt.Println(f(nil), f(s), f(t), w.Is(t));
    var recvʗ2 = builtin.nonnil(w);
    var next = [GoWrapper("chain[...].Next-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] () => ((ж<node>)(recvʗ2.Next()));
    w = new nodeжchain(s);
    var evalᴛ1 = next();
    var evalᴛ2 = ((ж<node>)(w.Next()));
    fmt.Println(evalᴛ1.n, evalᴛ2.n);
    Func<ж<node>, bool> g = default;
    var recvʗ3 = builtin.nonnil(w);
    g = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ3.Is(p1);
    var evalᴛ3 = g(s);
    var recvʗ4 = builtin.nonnil(w);
    var evalᴛ4 = askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ4.Is(p1), nil);
    var recvʗ5 = builtin.nonnil(w);
    var evalᴛ5 = askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ5.Is(p1), s);
    var recvʗ6 = builtin.nonnil(new nodeHolder(w).get());
    fmt.Println(evalᴛ3, evalᴛ4, evalᴛ5, askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ6.Is(p1), s));
    var recvʗ7 = builtin.nonnil(w);
    var recvʗ8 = builtin.nonnil(new nodeHolder(new nodeжchain(t)).i);
    var fs = new Func<ж<node>, bool>[]{[GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ7.Is(p1), [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ8.Is(p1)}.slice();
    foreach (var (_, fΔ1) in range(fs)) {
        fmt.Println(fΔ1(s), fΔ1(nil));
    }
    var ok = s.n == 1 && (builtin.nonnil(w) is var recvʗ9 && askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ9.Is(p1), s));
    fmt.Println(ok);
    var recvʗ10 = builtin.nonnil(w);
    defer(ᴛ1 => fmt.Println("argument", ᴛ1), askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ10.Is(p1), s), ref ᒐ);
    var recvʗ11 = builtin.nonnil(w);
    defer(askNode, [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ11.Is(p1), (ж<node>)(nil), ref ᒐ);
    var wʗ1 = w;
    defer((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil(wʗ1), (ж<node>)(nil), ref ᒐ);
    var wʗ2 = w;
    defer((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil(wʗ2), s, ref ᒐ);
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    var sʗ1 = s;
    var recvʗ12 = builtin.nonnil(w);
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func1")] (Func<ж<node>, bool> fΔ2) => {
        doneʗ1.ᐸꟷ(fΔ2(sʗ1));
    }, [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ12.Is(p1));
    fmt.Println(ᐸꟷ(done));
    var wʗ3 = w;
    goǃ((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil(wʗ3), (ж<node>)(nil));
    var sʗ2 = s;
    var wʗ4 = w;
    defer([GoFunc("methodValues.func2")] () => {
        var recvʗ13 = builtin.nonnil(wʗ4);
        fmt.Println("literal", askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ13.Is(p1), sʗ2));
    }, ref ᒐ);
    chain<nodeжchain> none = default;
    var noneʗ1 = none;
    fmt.Println(!AreEqual(panicsAt([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func3")] () => {
        var recvʗ14 = builtin.nonnil(noneʗ1);
        var fΔ3 = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ14.Is(p1);
        fΔ3(nil);
    }), (@string)("none")));
    var noneʗ2 = none;
    fmt.Println(!AreEqual(panicsAt([GoFunc("methodValues.func4")] () => {
        var recvʗ15 = builtin.nonnil(noneʗ2);
        _ = (Func<ж<node>, bool>)([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ15.Is(p1));
    }), (@string)("none")));
    var noneʗ3 = none;
    fmt.Println(!AreEqual(panicsAt([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func5")] () => { GoFrame ᒐ = default; try {
        var noneʗ4 = noneʗ3;
        defer((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil(noneʗ4), (ж<node>)(nil), ref ᒐ);
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), (@string)("none")));
    fmt.Println(sameNode<nodeжchain>(s));
    [GoFunc("methodValues.func6")] chain<nodeжchain> order(chain<nodeжchain> i) {
        fmt.Println("receiver");
        return i;
    }
    [GoFunc("methodValues.func7")] nint first() {
        fmt.Println("first");
        return 1;
    }
    var evalᴛ6 = first();
    var recvʗ16 = builtin.nonnil(order(w));
    fmt.Println(evalᴛ6, askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ16.Is(p1), s));
    var (e, p) = (new nodeEmbeds(w), Ꮡ(new nodeEmbeds(new nodeжchain(t))));
    var recvʗ17 = builtin.nonnil(e.chain);
    var recvʗ18 = builtin.nonnil(p.Value.chain);
    var recvʗ19 = builtin.nonnil(new nodeOuter(p).nodeEmbeds.Value.chain);
    var es = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ17.Is(p1);
    var ps = [GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ18.Is(p1);
    var pp = [GoWrapper("chain[...].Next-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] () => ((ж<node>)(recvʗ19.Next()));
    (e.chain, p.chain) = (new nodeжchain(t), new nodeжchain(s));
    var evalᴛ7 = es(s);
    var evalᴛ8 = ps(t);
    var evalᴛ9 = pp();
    var recvʗ20 = builtin.nonnil(p.Value.chain);
    var evalᴛ10 = askNode([GoWrapper("chain[...].Is-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] (ж<node> p1) => recvʗ20.Is(p1), s);
    fmt.Println(evalᴛ7, evalᴛ8, evalᴛ9.n, evalᴛ10);
    var pʗ1 = p;
    defer((ᴛ0, ᴛ1) => ᴛ0.Is(ᴛ1), builtin.nonnil((~pʗ1).chain), (ж<node>)(nil), ref ᒐ);
    fmt.Println(afterFirst().n);
    var sʗ3 = s;
    var tʗ1 = t;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValues.func8")] () => {
        var h = new nodeHolder(new nodeжchain(tʗ1));
        var recvʗ21 = builtin.nonnil(h.i);
        var n = [GoWrapper("chain[...].Next-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] () => ((ж<node>)(recvʗ21.Next()));
        h.i = new nodeжchain(sʗ3);
        fmt.Println(n().n);
    })();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static chain<nodeжchain> firstNode = new nodeжchain(Ꮡ(new node(7)));

internal static chain<nodeжchain> recvᴛ1ʗ = builtin.nonnil(firstNode);
internal static Func<ж<node>> afterFirst = [GoWrapper("chain[...].Next-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.node")] () => ((ж<node>)(recvᴛ1ʗ.Next()));

} // end main_package
