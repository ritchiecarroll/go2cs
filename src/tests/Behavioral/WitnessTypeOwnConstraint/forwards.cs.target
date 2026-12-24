namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Ref {
    internal @string s;
}

internal static @string Conv⁔(/*this*/ ref Ref r, @string s) {
    r.s += s;
    return r.s;
}

internal static void Put⁔(/*this*/ ref Ref r, nint k, nint v) {
    var evalᴛ1 = fmt.Sprint(k, "=", v, ";");
    r.s += evalᴛ1;
}

partial interface Conv<A, T> {
    //  Type constraints: *T
    // Derived operators: none
    A Conv(A _);
}

partial interface ConvPlus<T> {
    //  Type constraints: *T
    // Derived operators: none
    @string Conv(@string _);
}

internal static partial A convOne<A, T, PTΔConv>(ж<T> p, A a)
    /* where PT : Conv[A, T] (erased: PT renders as ж<T>) */
    where PTΔConv : struct, ConvΔshape<ж<T>, A, T>
{ return PTΔConv.Conv(p, a); }

public static @string Concrete<T, PTΔConvPlus, PTΔConv>(ж<T> p)
    /* where PT : ConvPlus[T] (erased: PT renders as ж<T>) */
    where PTΔConvPlus : struct, ConvPlusΔshape<ж<T>, T>
    where PTΔConv : struct, ConvΔshape<ж<T>, @string, T>
{ return convOne<@string, T, PTΔConv>(p, (@string)"x"); }

partial interface KV<K, V, T> {
    //  Type constraints: *T
    // Derived operators: none
    void Put(K _Δp0, V _Δp1);
}

partial interface VK<V, K, T> {
    //  Type constraints: *T
    // Derived operators: none
    void Put(K _Δp0, V _Δp1);
}

internal static partial void pairOne<K, V, T, PTΔKV>(ж<T> p, K k, V v)
    /* where PT : KV[K, V, T] (erased: PT renders as ж<T>) */
    where PTΔKV : struct, KVΔshape<ж<T>, K, V, T>
{ PTΔKV.Put(p, k, v); }

public static void Repeated<X, T, PTΔVK, PTΔKV>(ж<T> p, X x)
    /* where PT : VK[X, X, T] (erased: PT renders as ж<T>) */
    where PTΔVK : struct, VKΔshape<ж<T>, X, X, T>
    where PTΔKV : struct, KVΔshape<ж<T>, X, X, T>
{ pairOne<X, X, T, PTΔKV>(p, x, x); }

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

partial interface Labeled<T, L> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
    L Label();
}

internal static void Set⁔(/*this*/ ref Ref r, @string s) { r.s = s; }
internal static @string Label⁔(/*this*/ ref Ref r) { return "ref "u8 + r.s; }

internal static partial void setOnly<T, PTΔSetter>(ж<T> p)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{ PTΔSetter.Set(p, "set"); }

public static partial @string Unmapped<T, PTΔLabeled, PTΔSetter>(ж<T> p)
    /* where PT : Labeled[T, string] (erased: PT renders as ж<T>) */
    where PTΔLabeled : struct, LabeledΔshape<ж<T>, T, @string>
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    setOnly<T, PTΔSetter>(p);
    return PTΔLabeled.Label(p);
}

partial interface stringish {
    @string String();
}

partial struct note {
    internal @string s;
}

internal static @string String(this ref note n) { return n.s; }

internal partial interface ext_U /*dyn*/ {
    @string String();
}

internal static partial @string ext<U, UΔext_U>(U u)
    where UΔext_U : struct, ext_UΔshape<U>
{ return UΔext_U.String(u); }

internal static partial @string stringer<U, UΔStringer>(U u)
    where UΔStringer : struct, fmtꓸStringerΔshape<U>
{ return "<"u8 + UΔStringer.String(u) + ">"u8; }

internal static partial slice<T> labels<T, TΔstringish, TΔStringer>(T x)
    where TΔstringish : struct, stringishΔshape<T>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔstringish.String(x), ext<T, ext_UΔshapeViastringish<T, TΔstringish>>(x), stringer<T, TΔStringer>(x));
    return [x];
}

internal static void forwards() {
    fmt.Println("== forwards");
    ref var r = ref heap(new Ref(), out var Ꮡr);
    fmt.Println(Concrete<Ref, RefжConvPlusΔshape, RefжConvΔshape>(Ꮡr), Concrete<Ref, RefжConvPlusΔshape, RefжConvΔshape>(Ꮡr));
    Repeated<nint, Ref, RefжVKΔshape, RefжKVΔshape>(Ꮡr, 1);
    fmt.Println(r.s);
    fmt.Println(Unmapped<Ref, RefжLabeledΔshape, RefжSetterΔshape>(Ꮡr));
    fmt.Println(len(labels<ж<note>, noteжstringishΔshape, noteжfmtꓸStringerΔshape>(Ꮡ(new note("t")))));
}

} // end main_package
