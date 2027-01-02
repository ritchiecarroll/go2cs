namespace go;

using fmt = fmt_package;

partial class main_package {

internal static partial any /*r*/ tryMake(nint length, nint capacity) { any r = default; GoFrame ᒐ = default; try {
    defer([GoFunc("tryMake.func1")] () => {
        r = recover();
    }, ref ᒐ);

    slice<byte> b = default;

    if (capacity < 0) {
        b = new slice<byte>(length);
    } else {
        b = new slice<byte>(length, capacity);
    }

    _ = b;

    r = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

partial struct ints /*[]nint*/;
partial struct empty {
}

internal static partial void tryCap(@string name, Func<(nint, nint)> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("tryCap.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, r);
        }
    }, ref ᒐ);
    var (l, c) = f();
    fmt.Println(name, l, c);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void capacities() {
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>([5, 3]), array<nint>([5, 0]), array<nint>([5, -1]), array<nint>([5, -7]), array<nint>([0, -1]), array<nint>([-1, -1]), array<nint>([-1, 2]), array<nint>([5, 5]), array<nint>([5, 6]), array<nint>([0, 0]), array<nint>([unchecked((nint)(8589934592L)), 2]), array<nint>([unchecked((nint)(8589934592L)), -1])}.slice(), 2))) {
        var p = vᴛ1.Clone();

        nint lΔ1 = p[0];
        nint cΔ1 = p[1];
        tryCap(fmt.Sprint("ints ", lΔ1, " ", cΔ1), [GoFunc("capacities.func1")] () => {
            var s = new slice<nint>(lΔ1, cΔ1);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("empty ", lΔ1, " ", cΔ1), [GoFunc("capacities.func2")] () => {
            var s = new slice<empty>(lΔ1, cΔ1);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("arrays ", lΔ1, " ", cΔ1), [GoFunc("capacities.func3")] () => {
            var s = GoReflect.WithElemDims(new slice<array<nint>>(lΔ1, () => new(2), cΔ1), 2);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("named ", lΔ1, " ", cΔ1), [GoFunc("capacities.func4")] () => {
            var s = new ints(lΔ1, cΔ1);
            return (len(s), cap(s));
        });
    }

    nint l = 3;
    nint c = 1;
    tryCap("append", [GoFunc("capacities.func5")] () => {
        var s = appendꓸꓸꓸ(slice<nint>([1]), new slice<nint>(l, c));
        return (len(s), l);
    });
    tryCap("generic", [GoFunc("capacities.func6")] () => {
        var s = makeOf<ints, nint>(l, c);
        return (len(s), cap(s));
    });
    tryCap("generic in range", [GoFunc("capacities.func7")] () => {
        var s = makeOf<slice<@string>, @string>(c, l);
        return (len(s), cap(s));
    });
    tryCap("generic big", [GoFunc("capacities.func8")] () => {
        var s = makeOf<ints, nint>(unchecked((nint)(8589934592L)), l);
        return (len(s), cap(s));
    });
    foreach (var (_, cΔ2) in range(slice<nint>([-1, -2, 2]))) {
        tryCap(fmt.Sprint("generic cap ", cΔ2), [GoFunc("capacities.func9")] () => {
            var s = makeOf<ints, nint>(5, cΔ2);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("generic []int cap ", cΔ2), [GoFunc("capacities.func10")] () => {
            var s = makeOf<slice<nint>, nint>(5, cΔ2);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("generic empty cap ", cΔ2), [GoFunc("capacities.func11")] () => {
            var s = makeOf<slice<nint>, nint>(0, cΔ2);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("generic len -1 cap ", cΔ2), [GoFunc("capacities.func12")] () => {
            var s = makeOf<slice<nint>, nint>(-1, cΔ2);
            return (len(s), cap(s));
        });
    }
    foreach (var (_, cΔ3) in range(slice<nint>([-1, 5, 6]))) {
        tryCap(fmt.Sprint("generic arrays 5 ", cΔ3), [GoFunc("capacities.func13")] () => {
            var s = makeOf<slice<array<nint>>, array<nint>>(5, cΔ3);
            return (len(s), cap(s));
        });
        tryCap(fmt.Sprint("generic int64 0 ", cΔ3), [GoFunc("capacities.func14")] () => {
            var s = makeOf64<ints, nint, int64>(0, (int64)cΔ3);
            return (len(s), cap(s));
        });
    }
    tryCap("generic len and a constant", [GoFunc("capacities.func15")] () => {
        var s = makeSum<ints, nint>(new ints(new nint[]{}.slice()));
        return (len(s), cap(s));
    });
    tryCap("generic no cap", [GoFunc("capacities.func16")] () => {
        var s = makeLen<ints, nint>(l);
        return (len(s), cap(s));
    });
}

internal static S makeOf<S, E>(nint l, nint c)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return make<S>(l, c); }
internal static S makeLen<S, E>(nint l)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return make<S>(l); }

internal static S makeOf64<S, E, I>(nint l, I c)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where I : /* ~int64 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return make<S>(l, (nint)(builtin.ConvertToUInt64<I>(c))); }
internal static S makeSum<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return make<S>(0, len(s) + -1); }

internal static void main() {
    fmt.Println(tryMake(4, -1));
    fmt.Println(tryMake(0, -1));
    fmt.Println(tryMake(-1, -1));
    fmt.Println(tryMake(unchecked((nint)(4611686018427387904L)), -1));
    fmt.Println(tryMake(1, unchecked((nint)(4611686018427387904L))));
    capacities();
}

} // end main_package
