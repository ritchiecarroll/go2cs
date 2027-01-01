namespace go;

using fmt = fmt_package;
using @base = PointerMethodForeignConstraint.base_package;
using low = PointerMethodForeignConstraint.low_package;
using PointerMethodForeignConstraint;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct param {
    internal @string s;
    internal nint n;
}

internal static error Build(this ref param p, @string s) {
    (p.s, p.n) = (s, p.n + 1);
    return default;
}

internal static @string Name(this ref param p) { return fmt.Sprint(p.s, p.n); }

partial struct result<T> {
    internal @string key;
    internal low.Reference<T> value;
}

internal static partial (ж<N>, error) extract<N, TΔBuildable>(@string label)
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("extract[...].func1")] (ж<N>, error) build(@string l) {
        ж<N> n = @new<N>();
        var err = TΔBuildable.Build(n, l);
        return (n, err);
    }
    return build(label);
}

internal static partial (map<@string, low.Reference<ж<N>>>, error) values<N, TΔBuildable>(params ꓸꓸꓸstring keysʗp)
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    var keys = keysʗp.sslice();

    var ch = new channel<result<ж<N>>>(len(keys));
    foreach (var (_, k) in range(keys)) {
        var chʗ1 = ch;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("values[...].func1")] () => {
            ж<N> n = @new<N>();
            var err = TΔBuildable.Build(n, k); if (err != nil) {
                chʗ1.ᐸꟷ(new result<ж<N>>());
                return;
            }
            chʗ1.ᐸꟷ(new result<ж<N>>(key: k, value: new low.Reference<ж<N>>(Value: n, Key: k)));
        });
    }
    var @out = new map<@string, low.Reference<ж<N>>>{};
    foreach (var _ᴛ1 in range(len(keys))) {
        var r = ᐸꟷ(ch); if (r.key != ""u8) {
            @out[r.key] = r.value;
        }
    }
    if (len(@out) == 0) {
        return (default, low.ErrEmpty);
    }
    return (@out, default);
}

internal static partial (@string, error) forward<N, TΔBuildable>(@string label)
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    var (n, err) = extract<N, TΔBuildable>(label);
    if (err != nil) {
        return ("", err);
    }
    return (((any)n.OrTypedNil())._<low.Named>().Name(), default);
}

internal static (ж<N>, bool) erased<N, TΔBuildable>(ж<N> v)
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    ж<N> t = v;
    return (t, t == nil);
}

internal static partial @string zero<N, TΔBuildable>()
    /* where T : low.Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, low.BuildableΔshape<ж<N>, N>
{
    ж<N> t = builtin.GoZero<ж<N>>();
    return TΔBuildable.Name(t);
}

internal static void main() {
    var (a, err) = extract<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>("a");
    var (b, _) = extract<param, low.BuildableΔshapeDyn<ж<param>, param>>("b");
    fmt.Println(a.S, b.s, err);
    (_, err) = extract<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>("");
    fmt.Println(err, AreEqual(err, low.ErrEmpty));

    (var m, err) = values<param, low.BuildableΔshapeDyn<ж<param>, param>>("x", "y", "z");
    fmt.Println(len(m), m["y"].Value.Name(), m["z"].Key, err);
    (var p, err) = values<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>("");
    fmt.Println(p == nil, err);

    var (ᴛ1, ᴛ2) = forward<param, low.BuildableΔshapeDyn<ж<param>, param>>("f");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = forward<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>("g");
    fmt.Println(ᴛ3, ᴛ4);
    (var all, err) = @base.All<param, low.BuildableΔshapeDyn<ж<param>, param>>("1", "2");
    var evalᴛ1 = all[1].Name();
    fmt.Println(all[0].s, evalᴛ1, err);
    (var some, err) = @base.All<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>("1", "", "3");
    fmt.Println(len(some), some[0].S, err);
    (var r, err) = low.Extract<param, low.BuildableΔshapeDyn<ж<param>, param>>("r");
    fmt.Println(r.Value.Name(), r.Key, err);

    var v = Ꮡ(new param(s: "same"));
    var (w, isNil) = erased<param, low.BuildableΔshapeDyn<ж<param>, param>>(v);
    w.s = "changed";
    var evalᴛ2 = zero<@base.Proxy, low.BuildableΔshapeDyn<ж<@base.Proxy>, @base.Proxy>>();
    fmt.Println(v.s, isNil, evalᴛ2);
    fmt.Printf("%T %T\n"u8, a.OrTypedNil(), r);
}

} // end main_package
