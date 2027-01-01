namespace go;

using lib = SelfArgumentConstraint.lib_package;
using fmt = fmt_package;
using SelfArgumentConstraint;

partial class main_package {

partial interface sizer<T> {
    nint size();
}

partial interface both<T> :
    sizer<T>
{
    @string name();
}

partial struct @file {
    internal nint n;
}

internal static nint size(this ref @file f) { return f.n; }
internal static @string name(this ref @file f) { return fmt.Sprint("file", f.n); }
internal static @string Name(this ref @file f) { return f.name(); }

partial struct dir {
    internal slice<ж<@file>> files;
}

internal static nint /*n*/ size(this ref dir d) {
    nint n = default;

    foreach (var (_, f) in range(d.files)) {
        n += f.size();
    }
    return n;
}
internal static @string name(this ref dir d) { return "dir"; }
internal static @string Name(this ref dir d) { return "Dir"; }

partial struct box<E> {
    internal E e;
}

internal static nint size<E>(this ref box<E> b) { return len(fmt.Sprint((b.e.ΔCopy()).OrTypedNilOf())); }
internal static @string name<E>(this ref box<E> b) { return fmt.Sprint("box", (b.e.ΔCopy()).OrTypedNilOf()); }

internal static sizer<T> asSizer<T, TΔboth>(T x)
    where TΔboth : struct, bothΔshape<T, T>
{
    x = x.ΔCopy();

    return ((sizer<T>)((both<T>)((any)(x).OrTypedNilOf())?._<both<T>>()));
}

internal static partial T /*best*/ largest<T, TΔsizer>(slice<T> xs)
    where TΔsizer : struct, sizerΔshape<T, T>
{
    T best = builtin.GoZero<T>();

    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (i == 0 || TΔsizer.size(x) > TΔsizer.size(best)) {
            best = x;
        }
    }
    return best;
}

internal static partial map<@string, T> byName<T, TΔboth>(params variadic<T> xsʗp)
    where TΔboth : struct, bothΔshape<T, T>
{
    var xs = xsʗp.sslice();

    var m = new map<@string, T>{};
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        m[TΔboth.name(x)] = x.ΔCopy();
    }
    return m;
}

partial struct list<T, TΔboth>
    where TΔboth : struct, bothΔshape<T, T>
{
    internal slice<T> items;
}

internal static ж<list<T, TΔboth>> add<T, TΔboth>(this ж<list<T, TΔboth>> Ꮡl, T x)
    where TΔboth : struct, bothΔshape<T, T>
{
    ref var l = ref Ꮡl.DerefOrNull();

    l.items = append(l.items, x.ΔCopy());
    return Ꮡl;
}

internal static partial nint /*n*/ total<T, TΔboth>(this ref list<T, TΔboth> l)
    where TΔboth : struct, bothΔshape<T, T>
{
    nint n = default;

    foreach (var (_, x) in range(l.items)) {
        n += TΔboth.size(x);
    }
    return n;
}

internal static partial void main() {
    var (f, g) = (Ꮡ(new @file(3)), Ꮡ(new @file(5)));
    var i = asSizer<ж<@file>, @fileжbothΔshape>(f);
    f.n = 4;
    fmt.Println(i.size(), i._<sizer<ж<@file>>, ж<@file>>() == f, i._<sizer<ж<@file>>, both<ж<@file>>>().name());
    fmt.Printf("%T\n"u8, i);
    fmt.Println(largest<ж<@file>, @fileжsizerΔshape>(slice<ж<@file>>([f, g])) == g, largest<ж<dir>, dirжsizerΔshape>(slice<ж<dir>>([])) == nil);
    fmt.Println(byName<ж<@file>, @fileжbothΔshape>(f, g)["file5"] == g, len(byName<ж<dir>, dirжbothΔshape>()));
    fmt.Println(@new<list<ж<@file>, @fileжbothΔshape>>().add(f).add(g).total(), @new<list<ж<dir>, dirжbothΔshape>>().add(Ꮡ(new dir([f, g]))).total());
    var b = Ꮡ(new box<nint>(12345));
    fmt.Println(asSizer<ж<box<nint>>, boxжbothΔshape<nint>>(b).size(), largest<ж<box<nint>>, boxжsizerΔshape<nint>>(slice<ж<box<nint>>>([b, Ꮡ(new box<nint>(1))])) == b, byName<ж<box<@string>>, boxжbothΔshape<@string>>(Ꮡ(new box<@string>("x")))["boxx"].e);
    var w = lib.Wrap<ж<@file>, lib.NamedΔshapeDyn<ж<@file>, ж<@file>>>(f);
    fmt.Println(w.Name(), w._<lib.Named<ж<@file>>, ж<@file>>() == f);
    var (@out, names) = lib.All<ж<@file>, lib.NamedΔshapeDyn<ж<@file>, ж<@file>>>(f, g);
    fmt.Println(@out[1] == g, names);
    var (ds, dn) = lib.All<ж<dir>, lib.NamedΔshapeDyn<ж<dir>, ж<dir>>>(Ꮡ(new dir()));
    fmt.Println(len(ds), dn);
    ж<@file> none = default;
    fmt.Println(asSizer<ж<@file>, @fileжbothΔshape>(none) == nil, asSizer<ж<@file>, @fileжbothΔshape>(none)._<sizer<ж<@file>>, ж<@file>>() == nil);
}

} // end main_package
