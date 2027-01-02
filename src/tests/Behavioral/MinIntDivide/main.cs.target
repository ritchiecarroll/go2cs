namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using os = os_package;

partial class main_package {

partial struct word /*num:int64*/;

partial struct small /*num:int32*/;

internal static nint i = Δmath.MinInt;
internal static int32 i32 = Δmath.MinInt32;
internal static readonly ж<int64> Ꮡi64 = new StaticBox<int64>(Δmath.MinInt64);
internal static ref int64 i64 => ref ((StaticBox<int64>)Ꮡi64).ValueSlot;
internal static rune r = Δmath.MinInt32;
internal static word w = Δmath.MinInt64;
internal static small s = Δmath.MinInt32;
internal static int8 i8 = Δmath.MinInt8;
internal static int16 i16 = Δmath.MinInt16;
internal static nint m1 = -1;
internal static nint zero = 0;
internal static nint calls = 0;

partial struct cell {
    internal int64 x;
    internal nint n;
}

partial struct holder {
    /*embed*/ internal ж<cell> cell;
}

internal static @string String(this holder h) { return fmt.Sprint(h.x); }

internal static nint counted(nint i) {
    calls++;
    return i;
}

internal static @string key() {
    calls++;
    return "k";
}

internal static ж<cell> fresh() {
    calls++;
    return Ꮡ(new cell(x: Δmath.MinInt64));
}

internal static slice<nint> ints() {
    calls++;
    return [Δmath.MinInt, 7];
}

internal static T div<T>(T a, T b)
    where T : /* ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return quo(a, b); }

internal static T mod<T>(T a, T b)
    where T : /* ~int8 | ~int16 | ~int32 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return rem(a, b); }

internal static T quoAny<T>(T a, T b)
    where T : /* ~int | ~int64 | ~uint8 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return quo(a, b); }

internal partial struct genericTargets_c<T> /*dyn*/ {
    internal T x;
}

internal static partial slice<T> genericTargets<T>(T a, T b)
    where T : /* ~int | ~int32 | ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var xs = slice<T>([a, a, a]);
    QuoAssign(ref xs[counted(0)], b);
    RemAssign(ref xs[counted(1)], b);

    var p = Ꮡ(xs, 2);
    QuoAssign(ref p.ValueSlot, b);

    var c = Ꮡ(new genericTargets_c<T>(a));
    var cʗ1 = c;
    [GoFunc("genericTargets[...].func1")] ж<genericTargets_c<T>> same() {
        calls++;
        return cʗ1;
    }
    QuoAssign(ref same().Value.x, b);

    var m = new map<@string, T>{["k"] = a};
    m.QuoAssign(key(), b);
    xs = append(xs, (~c).x, m["k"]);
    m.RemAssign(key(), b);

    return append(xs, m["k"]);
}

internal static slice<T> genericMinusOne<T>(T a)
    where T : /* int32 | int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var xs = slice<T>([a, a]);
    QuoAssign(ref xs[counted(0)], builtin.ConvertToType<T>(-1));
    xs[counted(1)] = default;

    return xs;
}

internal static void genericMap<M, T>(M m, T b)
    where M : /* ~map[string]T */ IMap<@string, T>, ISupportMake<M>, new()
    where T : /* ~int64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    m.QuoAssign(key(), b);
    m.QuoAssign(key(), b);
}

internal static @string localRem() {
    var rem = builtin.rem(i64, (int64)m1); if (rem == 0) {
        return fmt.Sprint(rem);
    }

    return "nonzero";
}

internal static int64 localConst(int64 a, int64 b) {
    const int64 quo = 3;
    return builtin.quo(a, b) + quo;
}

internal static int32 laterConst(int32 a, int32 b) {
    var r = builtin.rem(a, b);
    const int32 rem = 10;
    return r + rem;
}

internal static nint typeSwitch(any a, nint b) {
    switch (a.type()) {
    case nint quo: {
        return builtin.quo(quo, b);
    }}
    return 0;
}

internal static partial void arm(@string @class, Func<@string> f) { GoFrame ᒐ = default; try {
    if (len(os.Args) > 1 && os.Args[1] != @class) {
        return;
    }

    defer([GoFunc("arm.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(@class + ": panic:", r);
        }
    }, ref ᒐ);

    fmt.Println(@class + ":", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    genericCompound();
    arm("int", [GoFunc("main.func1")] () => fmt.Sprint(quo(i, m1) == Δmath.MinInt, " ", rem(i, m1)));
    arm("int32", [GoFunc("main.func2")] () => fmt.Sprint(quo(i32, (int32)m1), " ", rem(i32, (int32)m1)));
    arm("int64", [GoFunc("main.func3")] () => fmt.Sprint(quo(i64, (int64)m1), " ", rem(i64, (int64)m1)));
    arm("rune", [GoFunc("main.func4")] () => fmt.Sprint(quo(r, (rune)m1), " ", rem(r, (rune)m1)));
    arm("named int64", [GoFunc("main.func5")] () => fmt.Sprint(w / ((word)(int64)m1), " ", w % ((word)(int64)m1)));
    arm("named int32", [GoFunc("main.func6")] () => fmt.Sprint(s / ((small)(int32)m1), " ", s % ((small)(int32)m1)));
    arm("narrow", [GoFunc("main.func7")] () => fmt.Sprint((int8)(i8 / (int8)m1), " ", (int8)(i8 % (int8)m1), " ", (int16)(i16 / (int16)m1), " ", (int16)(i16 % (int16)m1)));
    arm("compound", [GoFunc("main.func8")] () => {
        var (q, m) = (i64, i64);
        q = quo(q, (int64)m1);
        m = rem(m, (int64)m1);
        return fmt.Sprint(q, " ", m);
    });
    arm("constant -1", [GoFunc("main.func9")] () => {
        var (q, m) = (i32, i32);
        q *= -1;
        m = 0;
        return fmt.Sprint(unchecked(-i) == Δmath.MinInt, " ", (nint)0, " ", unchecked(-i64), " ", (int64)0, " ", q, " ", m);
    });
    arm("ordinary", [GoFunc("main.func10")] () => fmt.Sprint(i64 / (int64)7, " ", i64 % (int64)7, " ", -7 / m1, " ", 7 % (m1 - 2)));
    arm("compound pointer", [GoFunc("main.func11")] () => {
        var p = Ꮡi64;
        ref var v = ref heap<int64>(p.Value, out var Ꮡv);
        p = Ꮡv;
        p.Value.QuoAssign((int64)m1);
        return fmt.Sprint(v);
    });
    arm("compound index expression", [GoFunc("main.func12")] () => {
        var sl = slice<int32>([0, Δmath.MinInt32, Δmath.MinInt32]);
        nint j = 0;
        sl[j + 1].QuoAssign((int32)m1);
        sl[len(sl) - 1].RemAssign((int32)m1);
        return fmt.Sprint(sl[1], " ", sl[2]);
    });
    arm("compound call index", [GoFunc("main.func13")] () => {
        calls = 0;
        var sl = slice<nint>([0, Δmath.MinInt]);
        sl[counted(1)].QuoAssign(m1);
        return fmt.Sprint(sl[1], " calls ", calls);
    });
    arm("compound map key", [GoFunc("main.func14")] () => {
        calls = 0;
        var m = new map<@string, int64>{["k"] = Δmath.MinInt64};
        m.QuoAssign(key(), (int64)m1);
        m.RemAssign(key(), (int64)m1);
        return fmt.Sprint(m["k"], " calls ", calls);
    });
    arm("compound call selector", [GoFunc("main.func15")] () => {
        calls = 0;
        ref var c = ref heap<ж<cell>>(fresh(), out var Ꮡc);
        var p = Ꮡc;
        (p.ValueSlot).x.RemAssign((int64)m1);
        fresh().x.QuoAssign((int64)m1);
        return fmt.Sprint(c.x, " calls ", calls);
    });
    arm("compound promoted", [GoFunc("main.func16")] () => {
        var h = new holder(Ꮡ(new cell(x: Δmath.MinInt64)));
        h.x = quo(h.x, (int64)m1);
        return fmt.Sprint(h);
    });
    arm("generic", [GoFunc("main.func17")] () => fmt.Sprint(div(i64, (int64)m1), " ", div(w, (word)(int64)m1), " ", mod(i32, (int32)m1), " ", mod(i8, (int8)m1),
            " ", quoAny(i, m1), " ", quoAny((uint8)200, (uint8)3)));
    arm("generic compound", [GoFunc("main.func18")] () => {
        calls = 0;
        var (a, b) = (genericTargets(i64, (int64)m1), genericTargets(w, (word)(int64)m1));
        var (c, d) = (genericTargets((small)(-7), (small)2), genericTargets(i, m1));
        return fmt.Sprint(a, " ", b, " ", c, " ", d, " calls ", calls);
    });
    arm("generic compound constant -1", [GoFunc("main.func19")] () => fmt.Sprint(genericMinusOne(i64), " ", genericMinusOne(i32)));
    arm("generic compound map type", [GoFunc("main.func20")] () => {
        calls = 0;
        var m = new map<@string, int64>{["k"] = Δmath.MinInt64};
        genericMap(m, (int64)m1);
        return fmt.Sprint(m["k"], " calls ", calls);
    });
    arm("constant -1 remainder of a nil selector", [GoFunc("main.func21")] () => {
        ж<cell> c = default;
        var rΔ1 = c.x * 0;
        return fmt.Sprint(rΔ1);
    });
    arm("constant -1 remainder of a promoted nil selector", [GoFunc("main.func22")] () => {
        holder h = new(nil);
        return fmt.Sprint(h.n * 0 == 0);
    });
    arm("constant -1 of an effectful dividend", [GoFunc("main.func23")] () => {
        calls = 0;
        var sl = slice<nint>([Δmath.MinInt]);
        nint rΔ2 = ints()[counted(0)] * 0;
        nint q = unchecked(-ints()[counted(0)]);
        return fmt.Sprint(rΔ2, " ", q == Δmath.MinInt, " ", sl[0] * 0, " calls ", calls);
    });
    arm("constant -1 remainder out of range", [GoFunc("main.func24")] () => {
        var sl = slice<nint>([1]);
        nint j = 3;
        return fmt.Sprint(sl[j] * 0);
    });
    arm("compound constant -1", [GoFunc("main.func25")] () => {
        var sl = slice<int64>([Δmath.MinInt64, 5]);
        nint j = 0;
        sl[j + 0] *= -1;
        sl[j + 1] = 0;
        return fmt.Sprint(sl[0], " ", sl[1]);
    });
    arm("constant dividend", [GoFunc("main.func26")] () => {
        const int64 big = /* math.MaxInt64 */ 9223372036854775807;
        int64 d64 = Δmath.MinInt64;
        var b = slice<byte>("abc"u8);
        return fmt.Sprint(5000 / (int64)m1, " ", len(b) % m1, " ", cap(b) / m1, " ", big / (int64)m1, " ", quo((int64)Δmath.MinInt64, (int64)m1), " ",
            quo(d64, (int64)m1));
    });
    arm("local named rem", localRem);
    arm("local constant or type switch named quo", [GoFunc("main.func27")] () => fmt.Sprint(localConst(i64, (int64)m1), " ", laterConst(i32, (int32)m1), " ", typeSwitch(i, m1)));
    arm("divide by zero", [GoFunc("main.func28")] () => fmt.Sprint(quo(i64, (int64)zero)));
    arm("remainder by zero", [GoFunc("main.func29")] () => fmt.Sprint(rem(i, zero)));
}

} // end main_package
