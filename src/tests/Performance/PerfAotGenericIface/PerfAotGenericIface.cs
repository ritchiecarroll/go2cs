namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Node {
    public nint Kind;
    public nint Pos;
}

partial interface Visitor<T> {
    nint Visit(T v);
}

partial interface Source<T> {
    (T, bool) Next();
    void Reset();
}

partial struct kindCounter {
    internal nint seen;
}

internal static nint Visit(this ref kindCounter k, ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    k.seen++;
    return n.Kind;
}

partial struct posSum {
    internal nint sum;
}

internal static nint Visit(this ref posSum p, ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    p.sum += n.Pos;
    return p.sum & 0xff;
}

partial struct maskOf<T>
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal T mask;
}

internal static nint Visit<T>(this maskOf<T> f, T v)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (nint)builtin.ConvertToUInt64<T>((T)(v & f.mask)); }

partial struct shiftOf<T>
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    internal nint by;
}

internal static nint Visit<T>(this shiftOf<T> f, T v)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return ((nint)builtin.ConvertToUInt64<T>(v)).Rsh((int64)(f.by)); }

partial struct cursor {
    internal nint i;
}

partial struct sliceSource<T> {
    internal slice<T> s;
    internal ж<cursor> c;
}

internal static (T, bool) Next<T>(this sliceSource<T> s) {
    T zero = builtin.GoZero<T>();
    if (s.c.i >= len(s.s)) {
        return (zero, false);
    }
    var v = s.s[s.c.i];
    s.c.i++;
    return (v, true);
}

internal static void Reset<T>(this sliceSource<T> s) { s.c.i = 0; }

internal static nint drive<T>(Source<T> src, slice<Visitor<T>> vs) {
    nint total = 0;
    src.Reset();
    for (;;) {
        var (v, ok) = src.Next();
        if (!ok) {
            break;
        }
        foreach (var (_, vis) in range(vs)) {
            total += vis.Visit(v);
        }
    }
    return total;
}

internal static nint run(nint rounds) {
    var nodes = new slice<ж<Node>>(512);
    foreach (var i in range(len(nodes))) {
        nodes[i] = Ꮡ(new Node(Kind: i % 23, Pos: i * 5));
    }
    var ints = new slice<nint>(512);
    foreach (var i in range(len(ints))) {
        ints[i] = i * 13 + 7;
    }

    var nodeSrc = new sliceSource<ж<Node>>(s: nodes, c: Ꮡ(new cursor()));
    var intSrc = new sliceSource<nint>(s: ints, c: Ꮡ(new cursor()));
    var nodeVisitors = slice<Visitor<ж<Node>>>([new kindCounterжVisitor(Ꮡ(new kindCounter())), new posSumжVisitor(Ꮡ(new posSum()))]);
    var intVisitors = slice<Visitor<nint>>([new maskOf<nint>(mask: 0x3f), new shiftOf<nint>(by: 2)]);

    nint total = 0;
    for (nint r = 0; r < rounds; r++) {
        total += drive<ж<Node>>(nodeSrc, nodeVisitors);
        total += drive<nint>(intSrc, intVisitors);
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(20000);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
