namespace go;

using fmt = fmt_package;
using Δmath = math_package;

partial class main_package {

partial interface signed<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int32 | ~int64 | ~uint8
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface cplx<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~complex64 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}

partial struct counter {
    internal nint n;
}

internal static nint next(this ref counter c) {
    c.n++;
    return c.n - 1;
}

partial struct parted<T> {
    internal T v;
    internal slice<T> xs;
    internal array<T> a = new(2);
}

internal static ж<parted<T>> at<T>(this ж<parted<T>> Ꮡh, ж<counter> Ꮡc) {
    ref var c = ref Ꮡc.DerefOrNull();

    c.next();
    return Ꮡh;
}

internal static partial void quoAssign<T>(T xʗp, T b)
    where T : /* signed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    ref var x = ref heap(xʗp, out var Ꮡx);

    var c = Ꮡ(new counter());
    var xs = slice<T>([x, x, x]);
    QuoAssign(ref xs[c.next()], b);
    RemAssign(ref xs[c.next()], b);
    QuoAssign(ref xs[len(xs) - 1], b);
    var p = Ꮡx;
    var cʗ1 = c;
    var pʗ1 = p;
    [GoFunc("quoAssign[...].func1")] ж<T> ptr() {
        cʗ1.next();
        return pʗ1;
    }
    QuoAssign(ref ptr().ValueSlot, b);
    var h = Ꮡ(new parted<T>(v: x, xs: xs, a: array<T>([x, x])));
    RemAssign(ref h.at(c).v, b);
    QuoAssign(ref h.at(c).xs[2], b);
    QuoAssign(ref h.at(c).a[1], b);
    var m = new map<nint, T>{[0] = x, [c.n] = xs[2]};
    m.QuoAssign(c.next(), b);
    var key = Ꮡ(new counter());
    m.RemAssign(key.next(), b);
    fmt.Println(xs, x, h.v, h.a.Clone(), m, c.n, key.n);
}

internal static void quoAssignIn<S, M, T>(S s, M m, T b)
    where S : /* ~[]T */ ISlice<T>, ISupportMake<S>, ISliceWrap<S, T>, new()
    where M : /* ~map[int]T */ IMap<nint, T>, ISupportMake<M>, new()
    where T : /* signed */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var c = Ꮡ(new counter());
    QuoAssign(ref s[c.next()], b);
    RemAssign(ref s[c.next()], b);
    m.QuoAssign(c.next(), b);
    m.RemAssign(c.next(), b);
    fmt.Println(s, m, c.n);
}

internal static void quoAssignComplex<T>(T b)
    where T : /* cplx */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{
    var c = Ꮡ(new counter());
    var x = builtin.ConvertToType<T>(1);
    var xs = slice<T>([x, x, builtin.ConvertToType<T>(3D + 4D.i())]);
    QuoAssign(ref xs[c.next()], b);
    var p = Ꮡ(xs, c.next());
    QuoAssign(ref p.ValueSlot, b);
    var h = Ꮡ(new parted<T>(v: x, a: array<T>([x, x])));
    QuoAssign(ref h.at(c).v, b);
    QuoAssign(ref h.at(c).a[1], b);
    var m = new map<nint, T>{[c.n] = x};
    m.QuoAssign(c.next(), b);
    fmt.Println(xs, h.v, h.a.Clone(), m, c.n);
}

internal static void genericCompound() { GoFrame ᒐ = default; try {
    quoAssign<nint>(Δmath.MinInt, -1);
    quoAssign<int64>(Δmath.MinInt64, -1);
    quoAssign<int32>(Δmath.MinInt32, -1);
    quoAssign<uint8>(200, 7);
    quoAssign<id>((id)Δmath.MinInt, (id)(-1));
    quoAssign<nint>(-17, 5);
    quoAssignIn(new ids(new id[]{Δmath.MinInt, 7}.slice()), new map<nint, id>{[2] = Δmath.MinInt, [3] = Δmath.MinInt}, (id)(-1));
    quoAssignIn(slice<int32>([Δmath.MinInt32, 7]), new byKey(new map<nint, int32>{[2] = Δmath.MinInt32, [3] = Δmath.MinInt32}), (int32)(-1));
    quoAssignComplex((complex128)0D);
    quoAssignComplex((complex64)0F);
    quoAssignComplex((named)0D);
    quoAssignComplex(complex(1D, 1D));
    quoAssignComplex(complex(Δmath.Inf(1), 0D));

    defer([GoFunc("genericCompound.func1")] () => {
        fmt.Println(recover());
    }, ref ᒐ);
    quoAssign<nint>(5, 0);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct id /*num:nint*/;

partial struct ids /*[]id*/;

partial struct byKey /*map[nint, int32]*/;

partial struct named /*num:complex128*/;

} // end main_package
