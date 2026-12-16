namespace go;

using fmt = fmt_package;
using lib = ForeignGenericClosedAdapterPairs.lib_package;
using ForeignGenericClosedAdapterPairs;

partial class main_package {

internal static void main() {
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
}

} // end main_package
