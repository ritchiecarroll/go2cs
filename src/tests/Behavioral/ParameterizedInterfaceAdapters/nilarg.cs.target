namespace go;

using fmt = fmt_package;
using lib = ParameterizedInterfaceAdapters.lib_package;
using ParameterizedInterfaceAdapters;
using System.Runtime.CompilerServices;
using ꓸꓸꓸAction = variadic<Action>;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸжS = variadic<ж<main_package.S>>;

partial class main_package {

partial interface I<T> 
    where T : I<T>{
    bool Same(T _);
}

partial struct S {
    internal nint n;
}

public static bool Same(this ж<S> Ꮡs, ж<S> o) {
    if (o == nil) {
        return Ꮡs == nil;
    }
    return Ꮡs == o;
}

partial struct picker {
}

internal static @string Take(this picker _, ж<S> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (Ꮡs == nil) {
        return "nil";
    }
    return fmt.Sprint(s.n);
}

internal static nint Many(this picker _, params ꓸꓸꓸжS sʗp) {
    var s = sʗp.sslice();

    return len(s);
}

internal static @string Two(this picker _, nint n, ж<S> s) { return fmt.Sprint(n, s == nil); }

partial struct slices {
}

internal static @string Take(this slices _, slice<nint> s) { return fmt.Sprint(s == nil, len(s)); }

internal static nint Many(this slices _, params variadic<slice<nint>> sʗp) {
    var s = sʗp.sslice();

    return len(s);
}

internal static @string Two(this slices _, nint n, slice<nint> s) { return fmt.Sprint(n, s == nil); }

partial struct funcs {
}

internal static @string Take(this funcs _, Action f) { return fmt.Sprint(f == nil); }

internal static nint Many(this funcs _, params ꓸꓸꓸAction sʗp) {
    var s = sʗp.sslice();

    return len(s);
}

internal static @string Two(this funcs _, nint n, Action s) { return fmt.Sprint(n, s == nil); }

partial struct anys {
}

internal static @string Take(this anys _, any f) { return fmt.Sprint(f == nil); }

internal static nint Many(this anys _, params ꓸꓸꓸany sʗp) {
    var s = sʗp.sslice();

    return len(s);
}

internal static @string Two(this anys _, nint n, any s) { return fmt.Sprint(n, s == nil); }

partial struct slot<T> {
    internal T v;
}

internal static slot<T> Set<T>(this slot<T> h, T v) {
    h = h.ΔClone();

    h.v = v.ΔCopy();
    return h;
}

partial interface W<T> 
    /* where T : W[T] (not a C# clause: a pointer does not implement W[T]) */{
    bool Alike(T _);
}

public static bool Alike(this ж<S> Ꮡs, ж<S> o) { return Ꮡs.Same(o); }

partial struct set<T, TΔW>
    where TΔW : struct, WΔshape<T, T>
{
    internal slice<T> items;
}

internal static nint Put<T, TΔW>(this ref set<T, TΔW> g, T v)
    where TΔW : struct, WΔshape<T, T>
{
    g.items = append(g.items, v.ΔCopy());
    return len(g.items);
}

internal static partial bool Has<T, TΔW>(this set<T, TΔW> g, T v)
    where TΔW : struct, WΔshape<T, T>
{ return len(g.items) > 0 && TΔW.Alike(g.items[0], v); }

partial interface both :
    I<SжI>
{
}

partial struct wrapped {
    /*embed*/ public I<SжI> I;
}

internal static partial bool same<T>(T x)
    where T : I<T>
{ return x.Same(x); }

internal static partial void nilArguments() { GoFrame ᒐ = default; try {
    var s = Ꮡ(new S(1));
    I<SжI> w = new SжI(s);
    fmt.Println(w.Same((ж<S>)(nil)), w.Same(s), w.Same((ж<S>)nil), same<SжI>(s));
    lib.J<lib.жJ<S>> j = new lib.жJ<S>(s);
    fmt.Println(j.Same((ж<S>)(nil)), j.Same(s));
    fmt.Println(lib.Ask<lib.жJ<S>>(s, (ж<S>)(nil)));
    var recvʗ1 = builtin.nonnil(w);
    var f = [GoWrapper("I[...].Same-fm", TypeArguments = "*go2cs/ParameterizedInterfaceAdapters.S")] (ж<S> p1) => recvʗ1.Same(p1);
    fmt.Println(f(nil), f(s));
    var g = ((Func<I<SжI>, ж<S>, bool>)([GoWrapper("I[...].Same")] (p0, p1) => builtin.wrapperRecv(p0).Same(p1)));
    fmt.Println(g(w, nil), g(w, s));
    var wʗ1 = w;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("nilArguments.func1")] () => {
        fmt.Println("deferred", wʗ1.Same((ж<S>)(nil)));
    }, ref ᒐ);
    var wʗ2 = w;
    defer((ᴛ0, ᴛ1) => ᴛ0.Same(ᴛ1), builtin.nonnil(wʗ2), (ж<S>)(nil), ref ᒐ);

    var set1 = Ꮡ(new set<ж<S>, SжWΔshape>());
    fmt.Println(set1.Put(s), set1.Put((ж<S>)(nil)), set1.Has(s), set1.Has((ж<S>)(nil)));
    W<ж<S>> a1 = new SжW(s);
    fmt.Println(a1.Alike(nil), a1.Alike(s));
    both b = new Sжboth(s);
    fmt.Println(b.Same((ж<S>)(nil)), new wrapped(new SжI(s)).I.Same((ж<S>)(nil)), new wrapped(new SжI(s)).I.Same(s));

    lib.Pick<ж<S>> p = new picker();
    fmt.Println(p.Take(nil), p.Many((ж<S>)(nil), s), p.Two(1, nil));
    lib.Pick<slice<nint>> q = new slices();
    fmt.Println(q.Take(default), q.Many((slice<nint>)(default), (slice<nint>)(default)), q.Two(1, default));
    lib.Pick<Action> r = new funcs();
    fmt.Println(r.Take(default), r.Many((Action)(default), (Action)(default)), r.Two(1, default));
    lib.Pick<any> a = new anys();
    fmt.Println(a.Take(default), a.Many((any)(default), (any)(default)), a.Two(1, default));
    fmt.Println(new slot<ж<S>>().Set((ж<S>)(nil)).v == nil, new slot<map<@string, nint>>().Set((map<@string, nint>)(default)).v == nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
