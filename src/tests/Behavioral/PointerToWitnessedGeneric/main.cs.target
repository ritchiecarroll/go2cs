namespace go;

using fmt = fmt_package;
using lib = PointerToWitnessedGeneric.lib_package;
using PointerToWitnessedGeneric;

partial class main_package {

partial struct num {
    internal nint n;
}

internal static nint Hash(this ref num a) { return a.n % 4; }

internal static bool ΔEquals(this ref num a, ж<num> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    return a.n == b.n;
}

partial interface sizer<T> {
    nint Size(T _);
}

partial struct sized<T>
    where T : fmt.Stringer
{
    internal nint extra;
}

internal static partial nint Size<T>(this ref sized<T> s, T v)
    where T : fmt.Stringer
{ return len(v.String()) + s.extra; }

partial struct label /*@string*/;

internal static @string String(this label l) { return "<"u8 + ((@string)l) + ">"u8; }

partial struct box<T, S, SΔsizer>
    where SΔsizer : struct, sizerΔshape<S, T>
{
    internal T v;
    internal S s;
}

internal static partial nint total<T, S, SΔsizer>(this ref box<T, S, SΔsizer> b)
    where SΔsizer : struct, sizerΔshape<S, T>
{ return SΔsizer.Size(b.s, b.v); }

internal static partial nint /*n*/ measure<T, S>(S s, params variadic<T> vsʗp)
    where S : sizer<T>
{
    nint n = default;
    var vs = vsʗp.sslice();
    s = s.ΔCopy();

    foreach (var (_, v) in range(vs)) {
        n += s.Size(v);
    }
    return n;
}

internal static nint each<T>(params variadic<T> vsʗp)
    where T : fmt.Stringer
{
    var vs = vsʗp;

    return measure<T, sizedжsizerᴾ<T>>(Ꮡ(new sized<T>(10)), vs.ꓸꓸꓸ);
}

internal static void main() {
    var s = lib.NewStore<ж<num>, ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>>, ж<num>>>(Ꮡ(new lib.Equal<ж<num>, lib.ItemΔshapeDyn<ж<num>, ж<num>>>()));
    foreach (var (_, vᴛ1) in range(slice<nint>([1, 5, 1, 9, 5]))) {
        ref var n = ref heap(new nint(), out var Ꮡn);
        n = vᴛ1;

        var (vΔ1, thereΔ1) = s.Put(Ꮡ(new num(n)));
        fmt.Print(vΔ1.n, " ", thereΔ1, "; ");
    }
    fmt.Println(s.Comparator().Calls);

    var w = lib.NewWords();
    w.Store.Put(Ꮡ(new lib.Word(S: "go")));
    var (_, there) = w.Store.Put(Ꮡ(new lib.Word(S: "go")));
    ж<lib.Store<ж<lib.Word>, ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, lib.ComparatorΔshapeDyn<ж<lib.Equal<ж<lib.Word>, lib.WordжItemΔshape>>, ж<lib.Word>>>> again = w.Store;
    fmt.Println(there, again == w.Store, again.Comparator().Calls);

    var b = Ꮡ(new box<label, ж<sized<label>>, sizedжsizerΔshape<label>>((@string)"abc", Ꮡ(new sized<label>(1))));
    b.s.extra++;
    fmt.Println(b.total(), measure<label, sizedжsizerᴾ<label>>(b.s, (@string)"x", (@string)"yz"), each<label>((@string)"p", (@string)"q"));

    any v = b.OrTypedNil();
    var (_, same) = v._<ж<box<label, ж<sized<label>>, sizedжsizerΔshape<label>>>>(ᐧ);
    var (_, other) = v._<ж<box<label, sizer<label>, sizerΔshapeOf<sizer<label>, label>>>>(ᐧ);
    fmt.Println(same, other);

    shared();
}

} // end main_package
