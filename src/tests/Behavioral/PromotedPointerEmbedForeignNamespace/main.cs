namespace go;

using bufio = bufio_package;
using sha3 = crypto.sha3_package;
using fmt = fmt_package;
using strings = strings_package;
using ptrembedns = global::go.go.ptrembedns_package;
using crypto;
using global::go.go;
using Δio = io_package;

partial class main_package {

partial interface tally {
    void Bump(nint n);
    void Rename(@string s);
    nint Total();
    void Stamp(nint n);
    @string Name();
}

partial struct single {
    /*embed*/ public ж<global::go.go.ptrembedns_package.Counter> Counter;
    internal @string tag;
}

partial interface meter {
    void Bump(nint n);
    void Raise(nint n);
    nint Total();
    nint Level();
    void Stamp(nint n);
    void Mark(nint n);
}

partial struct dual {
    /*embed*/ public ж<global::go.go.ptrembedns_package.Counter> Counter;
    /*embed*/ public ж<global::go.go.ptrembedns_package.Gauge> Gauge;
}

partial struct valued {
    /*embed*/ public global::go.go.ptrembedns_package.Counter Counter;
}

partial interface sponge {
    void Reset();
    nint BlockSize();
    (nint, error) Write(slice<byte> p);
}

partial struct shake {
    /*embed*/ public ж<crypto.sha3_package.SHAKE> SHAKE;
    internal nint outputLen;
}

partial interface byteReader {
    (byte, error) ReadByte();
}

partial struct reader {
    /*embed*/ public ж<bufio_package.Reader> Reader;
}

internal static partial void main() {
    var s = Ꮡ(new single(ptrembedns.NewCounter("one"), "s"));
    tally t = new singleжtally(s);
    t.Bump(3);
    t.Stamp(7);
    t.Rename("uno");
    fmt.Println("single", t.Total(), t.Name(), s.Value.Counter.Value.Total(), s.Value.Counter.Value.Name(), s.tag);

    var d = Ꮡ(new dual(ptrembedns.NewCounter("two"), ptrembedns.NewGauge()));
    meter m = new dualжmeter(d);
    m.Bump(4);
    m.Raise(5);
    m.Stamp(2);
    m.Mark(9);
    fmt.Println("dual", m.Total(), m.Level(), d.Value.Counter.Value.Total(), d.Value.Gauge.Value.Level());

    var v = Ꮡ(new valued(ptrembedns.NewCounter("three").Value));
    tally vt = new valuedжtally(v);
    vt.Bump(6);
    vt.Stamp(1);
    vt.Rename("tres");
    fmt.Println("valued", vt.Total(), vt.Name(), v.Value.Counter.Total(), v.Value.Counter.Name());

    sponge sp = new shakeжsponge(Ꮡ(new shake(sha3.NewSHAKE128(), 32)));
    sp.Write(slice<byte>("abc"u8));
    fmt.Println("shake", sp.BlockSize());
    sp.Reset();
    sp.Write(slice<byte>("abc"u8));
    var @out = new slice<byte>(8);
    sp._<sponge, ж<shake>>().Value.SHAKE.Read(@out);
    fmt.Printf("shake %x\n"u8, @out);

    byteReader br = new reader(bufio.NewReader(new strings_ReaderжReader(strings.NewReader("hi"))));
    var (b, _) = br.ReadByte();
    fmt.Println("reader", (@string)b);
}

} // end main_package
