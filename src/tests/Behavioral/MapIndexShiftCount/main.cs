namespace go;

using fmt = fmt_package;
using os = os_package;
using runtime = runtime_package;

partial class main_package {

internal static nuint wide = 40;
internal static nuint nine = 9;
internal static nint neg = -1;
internal static int64 big = 1099511627776L;
internal static int64 minus = -8;
internal static nint calls;

internal static nint key() {
    calls++;
    return 1;
}

internal static partial void arm(@string @class, Func<@string> f) { GoFrame ᒐ = default; try {
    if (len(os.Args) > 1 && os.Args[1] != @class) {
        return;
    }

    defer([GoFunc("arm.func1")] () => {
        var r = recover(); if (r != nil) {
            var (_, isRuntimeError) = r._<runtime.Error>(ᐧ);
            fmt.Println(@class + ": panic:", r, isRuntimeError);
        }
    }, ref ᒐ);

    fmt.Println(@class + ":", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static T shl<T>(T x, nuint n)
    where T : /* ~uint8 | ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    x = x.Lsh(n);
    return x;
}

internal static T shrSigned<T>(T x, nint n)
    where T : /* ~int8 | ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    return x.Rsh((int64)(n));
}

internal static T shrIndex<T>(map<nint, T> m, nuint n)
    where T : /* ~uint8 | ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    m[1] = m[1].Rsh(n);
    return m[1];
}

internal partial struct shlField_c<T> /*dyn*/ {
    internal T x;
}

internal static partial T shlField<T>(T x, nuint n)
    where T : /* ~uint8 | ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var c = Ꮡ(new shlField_c<T>(x));
    var cʗ1 = c;
    [GoFunc("shlField[...].func1")] ж<shlField_c<T>> same() {
        calls++;
        return cʗ1;
    }
    GoShift.LshAssign(ref same().Value.x, n);
    return (~c).x;
}

internal static T shrPointer<T>(T xʗp, nuint n)
    where T : /* ~int8 | ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var x = ref heap(xʗp, out var Ꮡx);

    var p = Ꮡx;
    GoShift.RshAssign(ref p.ValueSlot, n);
    return x;
}

internal static void shlMapType<M, T>(M m, nuint n)
    where M : /* ~map[int]T */ IMap<nint, T>, ISupportMake<M>, new()
    where T : /* ~uint8 | ~uint32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    m.LshAssign(key(), n);
}

internal static void main() {
    arm("uint32 const right", [GoFunc("main.func1")] () => {
        var m = new map<nint, uint32>{[1] = 0xFFFFFFFFU};
        m[1] = m[1].Rsh((uint64)40);
        return fmt.Sprint(m[1]);
    });
    arm("uint32 const left", [GoFunc("main.func2")] () => {
        var m = new map<nint, uint32>{[1] = 0xFF};
        m[1] = m[1].Lsh((uint64)40);
        return fmt.Sprint(m[1]);
    });
    arm("uint32 const in range", [GoFunc("main.func3")] () => {
        var m = new map<nint, uint32>{[1] = 0xFF00};
        m[1] >>= 8;
        return fmt.Sprint(m[1]);
    });
    arm("uint32 unbounded right", [GoFunc("main.func4")] () => {
        var m = new map<nint, uint32>{[1] = 0xFFFFFFFFU};
        m[1] = m[1].Rsh(wide);
        return fmt.Sprint(m[1]);
    });
    arm("uint8 const left", [GoFunc("main.func5")] () => {
        var m = new map<nint, uint8>{[1] = 0xFF};
        m[1] = m[1].Lsh((uint64)33);
        return fmt.Sprint(m[1]);
    });
    arm("uint8 unbounded right", [GoFunc("main.func6")] () => {
        var m = new map<nint, uint8>{[1] = 0xFF};
        m[1] = m[1].Rsh(wide);
        return fmt.Sprint(m[1]);
    });
    arm("uint8 unbounded in range", [GoFunc("main.func7")] () => {
        var m = new map<nint, uint8>{[1] = 0xFF};
        m[1] >>= 4;
        m[1] = m[1].Lsh(nine - 6);
        return fmt.Sprint(m[1]);
    });
    arm("int64 unbounded right", [GoFunc("main.func8")] () => {
        var m = new map<@string, int64>{["a"] = big, ["b"] = minus};
        m["a"] = m["a"].Rsh(wide + 30);
        m["b"] = m["b"].Rsh(wide + 30);
        return fmt.Sprint(m["a"], " ", m["b"]);
    });
    arm("missing key", [GoFunc("main.func9")] () => {
        var m = new map<nint, uint32>{};
        m[7] = m[7].Lsh(wide);
        var (v, ok) = m[7, ꟷ];
        return fmt.Sprint(v, " ", ok);
    });
    arm("key evaluated once", [GoFunc("main.func10")] () => {
        var m = new map<nint, uint32>{[1] = 0xFFFFFFFFU};
        calls = 0;
        m.RshAssign(key(), wide);
        return fmt.Sprint(m[1], " ", calls);
    });
    arm("negative count", [GoFunc("main.func11")] () => {
        var m = new map<nint, uint32>{[1] = 0xFF};
        m[1] = m[1].Lsh((int64)(neg));
        return fmt.Sprint(m[1]);
    });
    arm("type parameter", [GoFunc("main.func12")] () => fmt.Sprint(shl((uint8)0xFF, nine), " ", shl((uint32)0xFF, wide), " ", shl((uint8)1, 3)));
    arm("type parameter signed", [GoFunc("main.func13")] () => fmt.Sprint(shrSigned((int8)(-8), (nint)nine), " ", shrSigned((int64)big, (nint)wide + 30), " ", shrSigned((int8)64, 3)));
    arm("type parameter negative count", [GoFunc("main.func14")] () => fmt.Sprint(shrSigned((int8)1, neg)));
    arm("type parameter evaluated once", [GoFunc("main.func15")] () => {
        calls = 0;
        var m = new map<nint, uint32>{[1] = 0xFF};
        shlMapType<map<nint, uint32>, uint32>(m, 4);
        return fmt.Sprint(shlField((uint8)0xFF, nine), " ", shlField((uint32)0xFF, 4), " ", shrPointer((int8)(-8), wide), " ",
            shrPointer(big, 38), " ", m[1], " ", calls);
    });
    arm("type parameter map", [GoFunc("main.func16")] () => fmt.Sprint(shrIndex(new map<nint, uint8>{[1] = 0xFF}, nine), " ", shrIndex(new map<nint, uint32>{[1] = 0xFFFFFFFFU}, wide)));
}

} // end main_package
