namespace go.ExplicitConstraintInstantiation;

partial class lib_package {

partial interface Namer {
    @string Name();
}

public static partial @string Walk<N, NΔNamer>(slice<N> ns)
    where NΔNamer : struct, NamerΔshape<N>
{
    @string s = "walk:";
    foreach (var (_, n) in range(ns)) {
        s += NΔNamer.Name(n);
    }
    return s;
}

public static partial @string One<T>(T x)
    where T : Namer
{ return "one:"u8 + x.Name(); }

internal partial struct helper_v /*dyn*/ {
    public nint Q;
}

internal static nint helper() {
    var v = new helper_v(10);
    return v.Q;
}

public partial struct Shared_R0 /*dyn*/ {
    public nint Q;
}

public static Shared_R0 Shared() { return new Shared_R0(helper() + 1); }

public partial struct hidden {
    public nint H;
}

public partial struct Mentions_R0 /*dyn*/ {
    public hidden In;
}

public static Mentions_R0 Mentions() { return new Mentions_R0(new hidden(12)); }

public partial struct Pair_R0 /*dyn*/ {
    public nint A;
}

public static Pair_R0 Pair() { return new Pair_R0(1); }

public partial struct Rows_R0 /*dyn*/ {
    public nint R;
}

public static slice<Rows_R0> Rows() { return [new(2)]; }

public partial struct Ptr_R0 /*dyn*/ {
    public nint P;
}

public static ж<Ptr_R0> Ptr() { return Ꮡ(new Ptr_R0(3)); }

public partial struct Keyed_R0 /*dyn*/ {
    public nint K;
}

public static map<@string, Keyed_R0> Keyed() { return new map<@string, Keyed_R0>{["k"] = new(4)}; }

public partial struct Both_R0 /*dyn*/ {
    public nint B;
}

public static (Both_R0, error) Both() { return (new Both_R0(6), default); }

partial interface Mover<T> {
    T Move(T _);
}

public static partial T WalkAll<T, M, MΔMover>(slice<M> ms, T v)
    where MΔMover : struct, MoverΔshape<M, T>
{
    v = v.ΔCopy();

    foreach (var (_, m) in range(ms)) {
        v = MΔMover.Move(m, v);
    }
    return v;
}

public partial interface Count_T /*dyn*/ {
    nint Len();
}

public static partial nint /*n*/ Count<T, TΔCount_T>(slice<T> xs)
    where TΔCount_T : struct, Count_TΔshape<T>
{
    nint n = default;

    foreach (var (_, x) in range(xs)) {
        n += TΔCount_T.Len(x);
    }
    return n;
}

public static any Zero<T>(slice<T> xs) {
    T z = builtin.GoZero<T>();
    return (z).OrTypedNilOf();
}

public static Namer /*last*/ Last<T, TΔNamer>(slice<T> xs)
    where TΔNamer : struct, NamerΔshape<T>
{
    Namer last = default;

    T z = builtin.GoZero<T>();
    last = ((any)(z.ΔCopy()).OrTypedNilOf())?._<Namer>();
    foreach (var (_, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        last = ((any)(x.ΔCopy()).OrTypedNilOf())?._<Namer>();
    }
    return last;
}

public partial interface Boxed_T /*dyn*/ {
    @string Name();
}

public static slice<any> Boxed<T>(slice<T> xs) {
    var pad = new slice<T>(len(xs) + 1);
    copy(pad, xs);
    var @out = slice<any>([]);
    foreach (var (_, p) in range(pad)) {
        @out = append(@out, (any)((p.ΔCopy()).OrTypedNilOf()));
    }
    return @out;
}

} // end lib_package
