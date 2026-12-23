namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = InterfaceByMethodsConstraint.lib_package;
using InterfaceByMethodsConstraint;

partial class main_package {

partial interface rtype<T> {
    T Elem();
    reflect.Kind Kind();
}

internal static T indirect<T, TΔrtype>(T t)
    where TΔrtype : struct, rtypeΔshape<T, T>
{
    t = t.ΔCopy();

    while (TΔrtype.Kind(t) == reflect.Ptr) {
        t = TΔrtype.Elem(t);
    }
    return t;
}

partial interface State {
    nint Num();
    nint Hash();
    bool ΔEquals(lib.Collectable<State> _);
}

partial struct @base {
    internal nint n;
}

internal static nint Num(this ref @base b) { return b.n; }
internal static nint Hash(this ref @base b) { return b.n % 3; }
internal static partial bool ΔEquals(this ref @base b, lib.Collectable<State> o) {
    var (s, ok) = o._<State>(ᐧ);
    return ok && s.Num() == b.n;
}

partial struct end {
    /*embed*/ internal @base @base;
    internal @string name;
}

internal static nint Hash(this ref end e) { return e.@base.Hash(); }

partial interface coll<T> {
    nint Hash();
    bool ΔEquals(lib.Collectable<T> _);
}

partial struct eq<T, TΔcoll>
    where TΔcoll : struct, collΔshape<T, T>
{
    internal slice<T> seen;
}

internal static ж<eq<T, TΔcoll>> add<T, TΔcoll>(this ж<eq<T, TΔcoll>> Ꮡc, T v)
    where TΔcoll : struct, collΔshape<T, T>
{
    ref var c = ref Ꮡc.DerefOrNull();

    c.seen = append(c.seen, v.ΔCopy());
    return Ꮡc;
}

internal static nint /*n*/ sum<T, TΔcoll>(this ref eq<T, TΔcoll> c)
    where TΔcoll : struct, collΔshape<T, T>
{
    nint n = default;

    foreach (var (_, v) in range(c.seen)) {
        n += TΔcoll.Hash(v);
    }
    return n;
}

internal partial interface size_T /*dyn*/ {
    nint Len();
}

internal static nint /*n*/ size<T, TΔsize_T>(params variadic<T> xsʗp)
    where TΔsize_T : struct, size_TΔshape<T>
{
    nint n = default;
    var xs = xsʗp.sslice();

    foreach (var (_, x) in range(xs)) {
        n += TΔsize_T.Len(x);
    }
    return n;
}

partial interface list :
    lib.Lener
{
    @string At(nint _);
}
partial struct words /*[]@string*/;

internal static nint Len(this words w) { return len(w); }
internal static @string At(this words w, nint i) { return w[i]; }

internal partial interface double_T /*dyn*/ {
    nint Len();
}

internal static nint @double<T, TΔdouble_T>(T x)
    where TΔdouble_T : struct, double_TΔshape<T>
{ return size<T, size_TΔshapeViadouble_T<T, TΔdouble_T>>(x.ΔCopy(), x.ΔCopy()); }

internal static nint Len(this ref @base b) { return 1; }

partial interface hidden {
    nint id();
    void other();
}
partial struct tok {
    internal nint n;
}

internal static nint id(this tok t) { return t.n; }
internal static void other(this tok t) { }

partial interface ider {
    nint id();
}

internal static partial nint keep<T, TΔider>(T x)
    where TΔider : struct, iderΔshape<T>
{ return TΔider.id(x); }

internal static ж<lib.Eq<State, lib.CollectableΔshapeDyn<State, State>>> inst = Ꮡ(new lib.Eq<State, lib.CollectableΔshapeDyn<State, State>>());

internal static void main() { GoFrame ᒐ = default; try {
    ref var p = ref heap<ж<ж<slice<nint>>>>(@new<ж<slice<nint>>>(), out var Ꮡp);
    fmt.Println(indirect<reflect.Type, reflectꓸTypeᴠrtypeΔshape>(reflect.TypeOf(Ꮡp)), indirect<reflect.Type, reflectꓸTypeᴠrtypeΔshape>(reflect.TypeOf((nint)3)));
    var s = lib.NewStore<State, lib.Comparator<State>, lib.ComparatorΔshapeOf<lib.Comparator<State>, State>>(new lib_EqжComparator<State, InterfaceByMethodsConstraint.lib_package.CollectableΔshapeDyn<State, State>>(inst));
    var (a, e) = (Ꮡ(new @base(4)), Ꮡ(new end(new @base(4), "x")));
    var (_, dup) = s.Put(new baseжState(a));
    var (got, dup2) = s.Put(new endжState(e));
    var (_, dup3) = s.Put(new baseжState(Ꮡ(new @base(7))));
    fmt.Println(dup, dup2, AreEqual(got, ((State)new baseжState(a))), dup3);
    fmt.Println((Ꮡ(new eq<State, StateᴠcollΔshape>())).add(new baseжState(a)).add(new endжState(e)).add(new baseжState(Ꮡ(new @base(5)))).sum());
    fmt.Println(size<list, listᴠsize_TΔshape>(new words(new @string[]{"a", "b"}.slice()), new words(new @string[]{"c"}.slice())), size<list, listᴠsize_TΔshape>((list)new words(new @string[]{}.slice())));
    fmt.Println(lib.Size<lib.Size_T>(listᴠSize_T.ᐧFrom(((list)new words(new @string[]{"a", "b"}.slice())))), lib.Largest<list, lib.LenerΔshapeDyn<list>>(slice<list>([new words(new @string[]{"a"}.slice()), new words(new @string[]{"b", "c"}.slice())])).At(1));
    fmt.Println(@double<list, listᴠdouble_TΔshape>(new words(new @string[]{"q"}.slice())), @double<ж<@base>, @baseжdouble_TΔshape>(Ꮡ(new @base(1))), keep<hidden, hiddenᴠiderΔshape>((hidden)new tok(3)), AreEqual((Ꮡ(new eq<State, StateᴠcollΔshape>())).add(new baseжState(a)).seen[0], ((State)new baseжState(a))));
    defer([GoFunc("main.func1")] () => {
        fmt.Println("recovered:", recover());
    }, ref ᒐ);
    State none = default;
    (Ꮡ(new eq<State, StateᴠcollΔshape>())).add(none).sum();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
