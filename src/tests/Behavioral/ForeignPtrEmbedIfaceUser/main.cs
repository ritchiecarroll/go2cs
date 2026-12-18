namespace go;

using list = container.list_package;
using ring = container.ring_package;
using fmt = fmt_package;
using os = os_package;
using tabwriter = text.tabwriter_package;
using ForeignPtrEmbedIfaceLib = ForeignPtrEmbedIfaceLib_package;
using container;
using text;
using Δio = io_package;

partial class main_package {

partial interface accumulator {
    nint Add(nint delta);
    nint Total();
}

partial interface combo {
    nint Add(nint delta);
    void Set(nint v);
    nint Get();
}

partial struct meterBox {
    /*embed*/ public ж<ForeignPtrEmbedIfaceLib_package.Meter> Meter;
}

partial interface lener {
    nint Len();
}

partial struct List {
    /*embed*/ public ж<container.list_package.List> ΔList;
}

partial interface flushWriter {
    (nint, error) Write(slice<byte> buf);
    error Flush();
}

partial struct Writer {
    /*embed*/ public ж<text.tabwriter_package.Writer> ΔWriter;
}

partial struct sink {
    internal nint n;
}

internal static nint Len(this ref sink s) { return s.n; }

internal static (nint, error) Write(this ref sink s, slice<byte> buf) {
    s.n += len(buf);
    return (len(buf), default);
}

internal static error Flush(this ref sink s) { return default; }

partial struct Ring {
    internal nint n;
}

public static nint Len(this ref Ring r) { return r.n; }

internal static void main() {
    ref var box = ref heap<meterBox>(new meterBox(Meter: ForeignPtrEmbedIfaceLib.NewMeter()), out var Ꮡbox);
    accumulator a = box;
    a.Add(5);
    a.Add(7);
    fmt.Println("value:", a.Total(), box.Meter.Total());

    accumulator p = new meterBoxжaccumulator(Ꮡbox);
    p.Add(10);
    fmt.Println("pointer:", p.Total(), box.Meter.Total());

    var pair = ForeignPtrEmbedIfaceLib.NewPair();
    combo c = new ForeignPtrEmbedIfaceLib_Pairжcombo(pair);
    c.Add(3);
    c.Set(42);
    fmt.Println("pair:", c.Get(), c.Add(1), pair.Value.Meter.Total());

    ref var st = ref heap<List>(new List(list.New()), out var Ꮡst);
    st.ΔList.PushBack((nint)1);
    st.ΔList.PushBack((nint)2);
    lener l = new Listжlener(Ꮡst);
    lener lv = st;
    st.ΔList.PushBack((nint)3);
    fmt.Println("stack:", l.Len(), lv.Len());

    ref var tb = ref heap<Writer>(new Writer(tabwriter.NewWriter(new os.FileжWriter(os.Stdout), 0, 8, 1, (byte)' ', 0)), out var Ꮡtb);
    flushWriter w = new WriterжflushWriter(Ꮡtb);
    w.Write(slice<byte>("col\tval\n"u8));
    w.Write(slice<byte>("a\t1\n"u8));
    w.Flush();

    flushWriter fw = new tabwriter_WriterжflushWriter(tabwriter.NewWriter(new os.FileжWriter(os.Stdout), 0, 8, 1, (byte)' ', 0));
    fw.Write(slice<byte>("x\ty\n"u8));
    fw.Flush();
    lener fl = new list_Listжlener(list.New());
    fmt.Println("foreign list:", fl.Len());
    lener fr = new ring_Ringжlener(ring.New(4));
    lener lr = new Ringжlener(Ꮡ(new Ring(n: 2)));
    fmt.Println("foreign ring:", fr.Len(), "local ring:", lr.Len());

    lener s = new sinkжlener(Ꮡ(new sink(n: 9)));
    fmt.Println("sink:", s.Len());
}

} // end main_package
