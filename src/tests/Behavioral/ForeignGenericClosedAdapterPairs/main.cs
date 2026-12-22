namespace go;

using fmt = fmt_package;
using lib = ForeignGenericClosedAdapterPairs.lib_package;
using ForeignGenericClosedAdapterPairs;

partial class main_package {

internal static partial void main() {
    lib.Aggregation a = new lib_HistᴠAggregation<int64>(new lib.Hist<int64>(Count: 3));
    lib.Aggregation b = new lib_HistᴠAggregation<float64>(new lib.Hist<float64>(Count: 2.5D));
    fmt.Println("aggregation", lib.Kind(a), lib.Kind(b));

    var si = Ꮡ(new lib.Stream<nint, @string>());
    var sb = Ꮡ(new lib.Stream<bool, float64>());
    lib.Bidi<nint, @string> x = new lib_StreamжBidi<nint, @string>(si);
    lib.Bidi<bool, float64> y = new lib_StreamжBidi<bool, float64>(sb);
    x.Send(1);
    x.Send(2);
    y.Send(true);
    fmt.Println("bidi", si.Sent(), sb.Sent(), x.Recv() == ""u8, y.Recv());

    lib.Receiver<@string> r = new lib_StreamжReceiver<nint, @string>(si);
    lib.Receiver<float64> s = new lib_StreamжReceiver<bool, float64>(sb);
    fmt.Println("receiver", r.Recv() == ""u8, s.Recv());

    var pi = Ꮡ(new lib.Pipe<nint, @string>(Closer: new shut("pi")));
    var pb = Ꮡ(new lib.Pipe<bool, float64>(Closer: new shut("pb")));
    lib.Duplex<nint, @string> u = new lib_PipeжDuplex<nint, @string>(pi);
    lib.Duplex<bool, float64> w = new lib_PipeжDuplex<bool, float64>(pb);
    lib.Tail<@string> t = new lib_PipeжTail<nint, @string>(pi);
    u.Send(7);
    w.Send(false);
    fmt.Println("duplex", u.Close(), w.Close(), t.Close(), pi.Sent(), pb.Sent(), t.Recv() == ""u8);

    lib.Named n = new lib_LabeledᴠNamed<int64>(new lib.Labeled<int64>(Named: new shut("int64"), V: 4));
    lib.Named m = new lib_LabeledᴠNamed<float64>(new lib.Labeled<float64>(Named: new shut("float64"), V: 0.5D));
    fmt.Println("named", n.Name(), m.Name());

    ref var into = ref heap<lib.Aggregation>(out var Ꮡinto);
    collect(ref into, (int64)6);
    fmt.Println("collect", lib.Kind(into), into._<lib.Aggregation, lib.Hist<int64>>().Total());
    collect(ref into, 1.5D);
    fmt.Println("collect", lib.Kind(into), into._<lib.Aggregation, lib.Hist<float64>>().Total());
    fmt.Println("label", label((int64)8).Name(), label(2.5D).Name());
}

internal static void collect<N>(ref lib.Aggregation dest, N n)
    where N : /* int64 | float64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    dest = new lib_HistᴠAggregation<N>(new lib.Hist<N>(Count: n));
}

internal static lib.Named label<N>(N n)
    where N : /* int64 | float64 */ IAdditionOperators<N, N, N>, ISubtractionOperators<N, N, N>, IMultiplyOperators<N, N, N>, IDivisionOperators<N, N, N>, IIncrementOperators<N>, IDecrementOperators<N>, IUnaryNegationOperators<N, N>, IEqualityOperators<N, N, bool>, IComparisonOperators<N, N, bool>, new()
{
    return new lib_LabeledᴠNamed<N>(new lib.Labeled<N>(Named: new shut(fmt.Sprint(n)), V: n));
}

partial struct shut {
    internal @string id;
}

internal static @string Close(this shut s) { return s.id + " closed"u8; }

internal static @string Name(this shut s) { return s.id; }

} // end main_package
