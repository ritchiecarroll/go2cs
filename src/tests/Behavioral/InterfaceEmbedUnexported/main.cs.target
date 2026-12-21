namespace go;

using fmt = fmt_package;

partial class main_package {

public partial interface isDescriptor {
    void ProtoType(Descriptor _);
}

partial interface Descriptor :
    isDescriptor
{
    @string FullName();
}

public partial interface isBase {
    nint @base();
}

public partial interface isMiddle :
    isBase
{
    nint middle();
}

partial interface Layered :
    isMiddle
{
    nint Top();
}

public partial struct secret {
    internal nint v;
}

public partial interface holder<T> {
    T Hold();
}

partial interface Holder :
    holder<secret>
{
    @string Label();
}

partial interface number<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: number
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

internal static T sum<T>(params variadic<T> xsʗp)
    where T : /* Number */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var xs = xsʗp.sslice();

    T total = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        total += x;
    }
    return total;
}

partial struct desc {
    internal @string name;
}

internal static void ProtoType(this desc d, Descriptor _) { }
internal static @string FullName(this desc d) { return d.name; }

partial struct layer {
    internal nint n;
}

internal static nint @base(this layer l) { return l.n; }
internal static nint middle(this layer l) { return l.n * 10; }
internal static nint Top(this layer l) { return l.n * 100; }

partial struct box {
    internal secret s;
}

internal static secret Hold(this box b) { return b.s; }
internal static @string Label(this box b) { return "box"; }

internal static partial @string describe(Descriptor d) {
    d.ProtoType(d);
    return d.FullName();
}

internal static partial nint depth(Layered l) {
    return l.@base() + l.middle() + l.Top();
}

internal static partial void main() {
    Descriptor d = new desc("google.protobuf.Any");
    fmt.Println(describe(d));

    var (_, ok) = d._<isDescriptor>(ᐧ); if (ok) {
        fmt.Println("marker ok");
    }

    Layered l = new layer(2);
    fmt.Println(depth(l));

    isMiddle m = l;
    fmt.Println(m.middle());

    Holder h = new box(new secret(42));
    fmt.Println(h.Label(), h.Hold().v);

    fmt.Println(sum<nint>(1, 2, 3), sum<int64>(4, 5));
}

} // end main_package
