namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface num<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int32 | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

internal static UntypedInt k => 2000000000;

internal static @string two<T>(T v, ж<T> p) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T"u8, (v).OrTypedNilOf(), p.OrTypedNil());
}

internal static @string late<T>(ж<T> p, T v) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T"u8, p.OrTypedNil(), (v).OrTypedNilOf());
}

internal static @string three<S, T>(S s, T v, ж<T> p)
    where S : /* ~[]any */ ISlice<any>, ISupportMake<S>, ISliceWrap<S, any>, new()
{
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T"u8, (v).OrTypedNilOf(), p.OrTypedNil());
}

internal static @string sl<T>(T v, slice<T> s) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T"u8, (v).OrTypedNilOf(), s);
}

internal static @string fn<T>(T v, Action<T> f) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
}

internal static @string ch<T>(T v, channel<T> c) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T"u8, (v).OrTypedNilOf(), c);
}

internal static @string nested<T>(T v, map<@string, slice<T>> m) {
    v = v.ΔCopy();

    return fmt.Sprintf("%T"u8, (v).OrTypedNilOf());
}

internal static @string pair<K, V>(K k, V v, map<K, V> m) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    return fmt.Sprintf("%T %T %T"u8, (k).OrTypedNilOf(), (v).OrTypedNilOf(), m);
}

internal static @string opt<T>(T v, params variadic<ж<T>> restʗp) {
    var rest = restʗp.sslice();
    v = v.ΔCopy();

    return fmt.Sprintf("%T %d"u8, (v).OrTypedNilOf(), len(rest));
}

internal static T sq<T>(T v, slice<T> s)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return v * v; }
internal static T sum<T>(T a, T b, map<nint, T> m)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static void say<T>(T a, map<nint, T> m, channel<bool> done)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    fmt.Printf("%T %v\n"u8, a, a + a);
    done.ᐸꟷ(true);
}

internal static T keep<T>(T v, ref T p) {
    v = v.ΔCopy();

    return v;
}

internal static T deref<T>(ж<T> Ꮡp, T def) {
    def = def.ΔCopy();
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return def;
    }
    return p.ΔCopy();
}

internal static @string inGeneric<E>(E e)
    where E : /* num */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    return two(e, nil) + " "u8 + two<nint>(5, nil) + " "u8 + fmt.Sprint(keep(e, ref ((ж<E>)default).DerefOrNull()));
}

internal static partial void main() { GoFrame ᒐ = default; try {
    fmt.Println(two<nint>(5, nil), two<nint>(k, nil), two((rune)'r', nil), two(1.5D, nil), two((@string)"s", nil), two(true, nil));
    fmt.Println(late<nint>(nil, 7), late(nil, (rune)'c'), three<slice<any>, nint>(slice<any>([]), 5, nil));
    fmt.Println(sl<nint>(5, default), fn<nint>(5, default), ch<nint>(5, default), nested<nint>(7, default));
    fmt.Println(pair<nint, nint>(1, 2, default), pair<@string, nint>((@string)"a", 2, default), pair<nint, @string>(1, (@string)"b", default));
    fmt.Println(sq<nint>(1 << 20, default), sq<nint>(3000000, default), sum<nint>(k, k, default), sum<nint>(k + 1, 2000000000, default), sum<nint>(-5, 1 << 30, default));
    fmt.Println(sum((float64)1D, 2.5D, default), sum((int32)1, (int32)2, default));
    fmt.Println(opt<nint>(5, (ж<nint>)(nil)), opt<nint>(5, (ж<nint>)(nil), (ж<nint>)(nil)), opt<nint>(5));

    ref var n = ref heap<nint>(7, out var Ꮡn);
    fmt.Println(late(Ꮡn, 7), sum(7, n, default), deref<nint>(nil, 5), deref(Ꮡn, 5), deref(nil, n), deref(nil, (@string)"x"));
    fmt.Println(keep((@string)"a", ref ((ж<@string>)default).DerefOrNull()), keep(n, ref ((ж<nint>)default).DerefOrNull()), keep<nint>(5, ref ((ж<nint>)default).DerefOrNull()), inGeneric((int32)3));

    var done = new channel<bool>(0);
    goǃ((ᴛ1, ᴛ2) => say<nint>(k, ᴛ1, ᴛ2), (map<nint, nint>)(default), done);
    ᐸꟷ(done);
    var doneʗ1 = done;
    defer([GoFunc("main.func1")] () => {
        ᐸꟷ(doneʗ1);
    }, ref ᒐ);
    func([GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
        defer((ᴛ1, ᴛ2) => say<nint>(1 << 30, ᴛ1, ᴛ2), (map<nint, nint>)(default), new channel<bool>(1), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    goǃ((ᴛ1, ᴛ2) => say(1.5D, ᴛ1, ᴛ2), (map<nint, float64>)(default), done);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
