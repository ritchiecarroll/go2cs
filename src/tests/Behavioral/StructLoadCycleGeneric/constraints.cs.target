namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Namer {
    @string Name();
}
partial struct Con<T>
    where T : Namer
{
    internal slice<T> xs;
    internal map<@string, T> ys;
}

public static void Add<T>(this ref Con<T> c, T t)
    where T : Namer
{ c.xs = append(c.xs, t.ΔCopy()); }
public static partial @string /*s*/ Names<T>(this Con<T> c)
    where T : Namer
{
    @string s = default;

    foreach (var (_, x) in range(c.xs)) {
        s += x.Name() + ";"u8;
    }
    return s;
}

partial struct Plain<T>
    where T : Namer
{
    internal slice<T> xs;
}
partial struct Cmp<T> {
    internal map<T, bool> set;
}

partial struct CA {
    internal CB b;
    internal @string n;
}
partial struct CB {
    [global::go.golib.GoTwinField(typeof(Con<CA>), "kids")] internal Con<Namer> ᵂkids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Con<CA> kids => ref global::go.golib.GoTwin.Shape<Con<Namer>, Con<CA>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂkids));
    [global::go.golib.GoTwinField(typeof(Plain<CA>), "plain")] internal Plain<Namer> ᵂplain;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Plain<CA> plain => ref global::go.golib.GoTwin.Shape<Plain<Namer>, Plain<CA>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂplain));
}

public static @string Name(this CA a) { return a.n; }

partial struct CK {
    internal nint i;
    internal ж<KB> p;
    internal KC q;
}
partial struct KB {
    internal Cmp<CK> c;
}
partial struct KC {
    [global::go.golib.GoTwinField(typeof(Ptrs<CK>), "c")] internal Ptrs<EmptyStruct> ᵂc;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Ptrs<CK> c => ref global::go.golib.GoTwin.Shape<Ptrs<EmptyStruct>, Ptrs<CK>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂc));
}
partial struct Ptrs<T> {
    internal ж<T> p;
    internal channel<T> c;
    internal any i;
}

internal static void constraints() {
    var a = new CA(n: "root");
    a.b.kids.Add(new CA(n: "x"));
    a.b.kids.Add(new CA(n: "y"));
    var c = a;
    c.b.kids.Add(new CA(n: "z"));
    c.b.plain.xs = [a];
    fmt.Println(a.b.kids.Names(), c.b.kids.Names(), c.b.plain.xs[0].Name(), len(c.b.kids.ys));
    var k = new CK(i: 1);
    k.q.c.p = Ꮡ(new CK(i: 2));
    var l = k;
    var m = new map<CK, nint>{[k] = 1};
    m[l]++;
    fmt.Println(k == l, m[k], len(m), k.q == l.q);
    l.q.c.i = (nint)5;
    m[l]++;
    fmt.Println(k == l, len(m), k.q.c == l.q.c);
}

} // end main_package
