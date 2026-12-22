namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct grid /*[5]nint*/;
partial struct id /*num:int64*/;

partial struct holder {
    internal /*[5]*/ ж<array<nint>> cells;
}

internal static void main() { GoFrame ᒐ = default; try {
    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3, 4, 5]), out var Ꮡa);
    var p = Ꮡa;
    var g = Ꮡ(new grid(new nint[]{1, 2, 3, 4, 5}.array()));
    var h = new holder(p);
    int64 i64 = 2;
    id named = 1;
    uint64 u64 = 3;
    int32 i32 = 1;
    uintptr up = 4;

    fmt.Println(p.Value[(nint)(i64)], p.Value[u64], p.Value[i32], p.Value[up], p.Value[(nint)(named)], p.Value[(nint)(i64 + 1)]);
    fmt.Println(a[(nint)(i64)], g.Value[(nint)(i64)], g.Value[(nint)(named)], h.cells.Value[(nint)(i64)], (p.Value)[(nint)(i64)], (Ꮡa).Value[(nint)(i64)]);

    p.Value[(nint)(i64)] = 7;
    p.Value[u64]++;
    p.Value[(nint)(named)] += 2;
    g.Value[(nint)(i64)] = 9;
    h.cells.Value[(nint)(i64 - 2)] = 6;
    var q = p.at<nint>((nint)(i64));
    q.Value += 1;
    fmt.Println(a, g.Value, p.slice((nint)(i64)), p.slice(0, (nint)(u64)));

    var nested = Ꮡ(new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 5, 6])}.array());
    nested.Value[(nint)(i64 - 1)][(nint)(i64)] = 8;
    var evalᴛ1 = get(ref (nested).DerefOrNull(), 1);
    var evalᴛ2 = first<int64>(ref (p).DerefOrNull(), 2);
    fmt.Println(nested.Value[(nint)(i64 - 1)][(nint)(i64)], nested.Value.Clone(), evalᴛ1, evalᴛ2);

    defer([GoFunc("main.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    i64 = 9;
    fmt.Println(p.Value[(nint)(i64)]);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static /*[3]*/ array<nint> get(ref array<array<nint>> p, int64 row) { return p[(nint)(row)].Clone(); }

internal static nint first<I>(ref array<nint> p, I i)
    where I : /* int64 | int32 */ IAdditionOperators<I, I, I>, ISubtractionOperators<I, I, I>, IMultiplyOperators<I, I, I>, IDivisionOperators<I, I, I>, IIncrementOperators<I>, IDecrementOperators<I>, IUnaryNegationOperators<I, I>, IModulusOperators<I, I, I>, IBitwiseOperators<I, I, I>, IShiftOperators<I, int, I>, IEqualityOperators<I, I, bool>, IComparisonOperators<I, I, bool>, new()
{ return p[(nint)(builtin.ConvertToUInt64<I>(i))]; }

} // end main_package
