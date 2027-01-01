namespace go.MethodsWithUnnamedTypes;

using io = io_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸBackend_m = variadic<lib_package.Backend_m>;

partial class lib_package {

public partial struct Backend_r /*dyn*/ {
public nint N;
}

public partial struct Backend_m /*dyn*/ {
public nint K;
}

public partial interface Backend_y /*dyn*/ {
    nint Len();
    nint Cap();
}

public partial interface Backend_x /*dyn*/ {
    nint Len();
}

public partial interface Backend_xᴛ1 /*dyn*/ {
    Backend_x In(Backend_x y);
}

partial interface Backend {
    @string Name();
    nint Each(Func<Each_f, nint> f);
    (slice<Backend_r> r, map<@string, ж<Backend_m>> m) Rows(nint n);
    nint Add(Backend_m k, params ꓸꓸꓸBackend_m moreʗp);
    Backend_y /*y*/ Grow(Backend_x x);
    nint Nest(Backend_xᴛ1 x);
}

partial struct Impl {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Impl i) { return i.N; }
public partial struct Each_f /*dyn*/ {
    public io.Writer W;
    public Func<io.Writer, error> F;
}

internal static partial nint Each⁔(/*this*/ ж<Impl> Ꮡi, Func<Each_f, nint> f) {
    return f(new Each_f(default, [GoFunc("(*Impl).Each.func1")] (io.Writer w) => {
        var (_, err) = io.WriteString(w, "from "u8 + Ꮡi.Value.N + "\n"u8);
        return err;
    }));
}
internal static (slice<Backend_r> r, map<@string, ж<Backend_m>> m) Rows⁔(/*this*/ ref Impl i, nint n) {
    return (slice<Backend_r>([new(n), new(n + 1)]), new map<@string, ж<Backend_m>>{["k"] = Ꮡ(new Backend_m(n))});
}
internal static nint Add⁔(/*this*/ ref Impl i, Backend_m k, params ꓸꓸꓸBackend_m moreʗp) {
    var more = moreʗp.sslice();

    foreach (var (_, m) in range(more)) {
        k.K += m.K;
    }
    return k.K;
}
internal static partial Backend_y /*y*/ Grow⁔(/*this*/ ref Impl i, Backend_x x) {
    return new List(x.Len(), 2 * x.Len());
}
internal static partial nint Nest⁔(/*this*/ ref Impl i, Backend_xᴛ1 x) {
    return x.In(new List(new nint[]{1, 2, 3}.slice())).Len();
}

partial struct Pair<A, B> {
    public A ΔA;
    public B ΔB;
}

internal static A First⁔<A, B>(/*this*/ Pair<A, B> p) { return p.ΔA.ΔCopy(); }

partial struct Table {
    public ж<Pair<NewTable_type, map<@string, NewTable_type>>> P;
}

public partial struct NewTable_type /*dyn*/ {
    public nint X;
}

public static Table NewTable() {
    return new Table(Ꮡ(new Pair<NewTable_type, map<@string, NewTable_type>>(new NewTable_type(3), new map<@string, NewTable_type>{["k"] = new(4)})));
}
public static slice<Pair<NewTable_type, Backend_x>> Pairs() {
    return [new(new NewTable_type(1), new List(new nint[]{1, 2}.slice()))];
}
public static nint Take(Pair<NewTable_type, nint> p) { return p.ΔA.X + p.ΔB; }

partial struct List /*[]nint*/;

internal static nint Len⁔(/*this*/ List l) { return len(l); }
internal static nint Cap⁔(/*this*/ List l) { return cap(l); }
internal static Backend_x In⁔(/*this*/ List l, Backend_x y) { return y; }

partial interface Walker {
    error Walk(Func<Walk_func_c, error> fn);
}

public partial interface Walk_func_c /*dyn*/ {
    error Close();
}

public static partial error Walk(Walker w) {
    return w.Walk([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Walk.func1")] (Walk_func_c c) => c.Close());
}

} // end lib_package
